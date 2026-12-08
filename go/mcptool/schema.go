package mcptool

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

/*
A tool's schemas are JSON Schema, held to a closed subset so "closed" can be
proved rather than hoped: every object says additionalProperties:false, no
combinator or $ref can open a hole, and every keyword is one this file knows.

Each string field may carry `x-zavon-type`, which decides what the gateway
does with it:

	(none)               scanned for credentials, personal details by shape
	                     and long high-entropy strings; a hit fails the call
	content              the organisation's own words (a stage's name, a
	                     page's text): scanned for credentials and personal
	                     details, not for entropy
	published-content    content the organisation has already published (a
	                     page naming its minister): scanned for credentials
	                     only; the one place a name may appear (§4)
	identifier           a short machine code (a stage code, a slug): as
	                     (none), at most 64 characters
	reference            an opaque reference minted by the gateway
	                     (x-zavon-ref names its kind); never scanned, always
	                     checked against the reference grammar
	console-url          a Zavon console address (a handoff's)
	organisation-amount  a money amount that is the organisation's own (its
	                     invoice's total), with x-zavon-reason saying why
	screenshot           a picture of the organisation's page, base64, in an
	                     answer only: never scanned as words (a picture is
	                     not text) and never passed on as text; the gateway
	                     checks its bytes, caps its size and hands it to the
	                     client as an image. It declares its maxLength, and
	                     its object carries a required sibling `text`, typed
	                     content or published-content: the words the
	                     renderer drew, which the shape scan reads (§4,
	                     Pictures going out)

secret, sealed, personal-id and personal are refused wherever they appear:
a tool never declares that it returns, or takes, one.
*/

// Position is where a schema stands.
type Position int

const (
	Input Position = iota
	Output
)

// The field kinds (x-zavon-type).
const (
	KindPlain      = ""
	KindContent    = "content"
	KindPublished  = "published-content"
	KindIdentifier = "identifier"
	KindReference  = "reference"
	KindConsoleURL = "console-url"
	KindOrgAmount  = "organisation-amount"
	KindScreenshot = "screenshot"
)

// ScreenshotText is the sibling field a screenshot's object must carry: the
// words the renderer drew.
const ScreenshotText = "text"

var knownKinds = map[string]bool{KindContent: true, KindPublished: true, KindIdentifier: true,
	KindReference: true, KindConsoleURL: true, KindOrgAmount: true, KindScreenshot: true}

var forbiddenKinds = map[string]bool{"secret": true, "sealed": true, "personal-id": true, "personal": true}

var allowedKeywords = map[string]bool{
	"type": true, "properties": true, "required": true, "additionalProperties": true, "items": true,
	"enum": true, "const": true, "description": true, "title": true, "minimum": true, "maximum": true,
	"minLength": true, "maxLength": true, "pattern": true, "format": true, "minItems": true, "maxItems": true,
	"default": true, "x-zavon-type": true, "x-zavon-ref": true, "x-zavon-reason": true, "$schema": true,
}

// personNames are fields that ARE a person (§4: no tool has a parameter
// that is a person, and none answers one). Refused unless the field is the
// organisation's published content.
var personNames = map[string]bool{
	"name": true, "first_name": true, "firstname": true, "last_name": true, "lastname": true, "surname": true,
	"full_name": true, "fullname": true, "display_name": true, "email": true, "email_address": true, "emails": true,
	"phone": true, "phone_number": true, "mobile": true, "cell": true, "cellphone": true, "telephone": true,
	"msisdn": true, "id_number": true, "identity_number": true, "idnumber": true, "passport": true,
	"passport_number": true, "address": true, "street": true, "street_address": true, "postal_address": true,
	"dob": true, "date_of_birth": true, "birthday": true, "birth_date": true, "signature": true, "photo": true,
	"avatar": true, "actor": true, "author": true, "assignee": true, "assignees": true, "submitter": true,
	"owner": true, "owner_email": true, "recipient": true, "recipients": true, "mentions": true,
}

// moneyNames are Zavon's money fields (§4 rule 2); in an answer only as the
// organisation's own amount, with a reason.
var moneyNames = map[string]bool{
	"credits": true, "credit": true, "balance": true, "plan": true, "price_version": true, "price_version_id": true,
	"fee": true, "fees": true, "price": true, "prices": true, "quota": true, "amount": true, "amount_cents": true,
	"total_cents": true, "cost": true, "charge": true,
}

// Field is one node of a compiled schema.
type Field struct {
	Type    string // the JSON type, "null" aside
	Kind    string // x-zavon-type
	RefKind string // x-zavon-ref, for a reference
	// MaxLength is a screenshot's declared maxLength (its base64 length).
	MaxLength int
	Props     map[string]*Field
	Items     *Field
}

// RefKind is a reference's kind (x-zavon-ref): what the gateway seals it as.
var RefKind = regexp.MustCompile(`^[a-z][a-z]{1,15}$`)

// Walk checks a schema against the closed subset and answers its fields.
// It decides every rule of the declaration that a schema carries (closed,
// field types, people, Zavon's money); compiling it for validating values
// is the gateway's business, not the wire's.
func Walk(raw json.RawMessage, pos Position) (*Field, error) {
	if len(raw) == 0 {
		return nil, errors.New("a schema is required")
	}
	var node map[string]any
	if err := json.Unmarshal(raw, &node); err != nil {
		return nil, errors.New("a schema is a JSON object")
	}
	if typeOf(node) != "object" {
		return nil, errors.New("a schema's root is an object")
	}
	return compile(node, "", pos)
}

func typeOf(node map[string]any) string {
	switch t := node["type"].(type) {
	case string:
		return t
	case []any:
		for _, x := range t {
			if s, ok := x.(string); ok && s != "null" {
				return s
			}
		}
	}
	return ""
}

func compile(node map[string]any, path string, pos Position) (*Field, error) {
	at := path
	if at == "" {
		at = "the root"
	}
	for k := range node {
		if !allowedKeywords[k] {
			return nil, fmt.Errorf("%s uses %q, which is outside the closed subset a tool's schema may use", at, k)
		}
	}
	f := &Field{Type: typeOf(node)}
	switch f.Type {
	case "object", "array", "string", "integer", "number", "boolean":
	default:
		return nil, fmt.Errorf("%s names its type (object, array, string, integer, number or boolean)", at)
	}
	if k, ok := node["x-zavon-type"]; ok {
		s, _ := k.(string)
		if forbiddenKinds[s] {
			return nil, fmt.Errorf("%s is typed %q: no tool takes or returns one", at, s)
		}
		if !knownKinds[s] {
			return nil, fmt.Errorf("%s: %q is not an x-zavon-type", at, s)
		}
		f.Kind = s
	}
	switch f.Kind {
	case KindReference:
		ref, _ := node["x-zavon-ref"].(string)
		if !RefKind.MatchString(ref) || f.Type != "string" {
			return nil, fmt.Errorf("%s: a reference is a string naming its kind in x-zavon-ref", at)
		}
		f.RefKind = ref
	case KindOrgAmount:
		if r, _ := node["x-zavon-reason"].(string); strings.TrimSpace(r) == "" {
			return nil, fmt.Errorf("%s: an organisation's amount says why it is the organisation's (x-zavon-reason)", at)
		}
		if f.Type != "integer" && f.Type != "number" && f.Type != "string" {
			return nil, fmt.Errorf("%s: an amount is a number or a string", at)
		}
	case KindIdentifier:
		if n, _ := node["maxLength"].(float64); n <= 0 || n > 64 {
			return nil, fmt.Errorf("%s: an identifier says its maxLength, at most 64", at)
		}
	case KindScreenshot:
		if pos != Output {
			return nil, fmt.Errorf("%s: a screenshot is in an answer only; no tool takes one", at)
		}
		n, _ := node["maxLength"].(float64)
		if n <= 0 || n != float64(int(n)) {
			return nil, fmt.Errorf("%s: a screenshot says its maxLength", at)
		}
		f.MaxLength = int(n)
	}
	if f.Kind != "" && f.Kind != KindOrgAmount && f.Type != "string" {
		return nil, fmt.Errorf("%s: x-zavon-type %q is for strings", at, f.Kind)
	}
	if _, ok := node["x-zavon-ref"]; ok && f.Kind != KindReference {
		return nil, fmt.Errorf("%s: x-zavon-ref belongs to a reference", at)
	}
	switch f.Type {
	case "object":
		if ap, ok := node["additionalProperties"].(bool); !ok || ap {
			return nil, fmt.Errorf("%s is an object and says additionalProperties: false", at)
		}
		props, _ := node["properties"].(map[string]any)
		f.Props = map[string]*Field{}
		names := make([]string, 0, len(props))
		for name := range props {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			child, ok := props[name].(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s.%s is a schema", at, name)
			}
			cf, err := compile(child, join(path, name), pos)
			if err != nil {
				return nil, err
			}
			lower := strings.ToLower(name)
			if personNames[lower] && cf.Kind != KindPublished {
				if pos == Input {
					return nil, fmt.Errorf("%s is a person; no tool takes one (people are reached as sets or references)", join(path, name))
				}
				return nil, fmt.Errorf("%s is a person; no tool answers one (people are references and counts)", join(path, name))
			}
			if pos == Output && moneyNames[lower] && cf.Kind != KindOrgAmount {
				return nil, fmt.Errorf("%s reads as Zavon's money; an amount that is the organisation's own is typed organisation-amount with a reason", join(path, name))
			}
			f.Props[name] = cf
		}
		if err := screenshotSiblings(node, f, path); err != nil {
			return nil, err
		}
	case "array":
		items, ok := node["items"].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s is an array and says what its items are", at)
		}
		it, err := compile(items, path+"[]", pos)
		if err != nil {
			return nil, err
		}
		if it.Kind == KindScreenshot {
			// Only an object can carry the words beside a picture.
			return nil, fmt.Errorf("%s[] is a screenshot; a screenshot sits in an object beside its %q", at, ScreenshotText)
		}
		f.Items = it
	default:
		if _, ok := node["properties"]; ok {
			return nil, fmt.Errorf("%s has properties but is not an object", at)
		}
	}
	return f, nil
}

// screenshotSiblings holds an object with a screenshot to its rule: the
// screenshot and a `text` of the renderer's words, typed content or
// published-content so the shape scan reads it, both required. A picture is
// not scanned; the words it shows are.
func screenshotSiblings(node map[string]any, f *Field, path string) error {
	required := map[string]bool{}
	if rs, ok := node["required"].([]any); ok {
		for _, r := range rs {
			if s, ok := r.(string); ok {
				required[s] = true
			}
		}
	}
	for name, cf := range f.Props {
		if cf.Kind != KindScreenshot {
			continue
		}
		t := f.Props[ScreenshotText]
		if t == nil || t.Type != "string" || (t.Kind != KindContent && t.Kind != KindPublished) {
			return fmt.Errorf("%s is a screenshot; its object carries the words it shows as %q, typed content or published-content", join(path, name), ScreenshotText)
		}
		if !required[name] || !required[ScreenshotText] {
			return fmt.Errorf("%s is a screenshot; it and %q are required", join(path, name), ScreenshotText)
		}
	}
	return nil
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}

// Field is a top-level property, or nil.
func (f *Field) Field(name string) *Field {
	if f == nil {
		return nil
	}
	return f.Props[name]
}

// HasProperty says whether a property of that name appears anywhere.
func (f *Field) HasProperty(name string) bool {
	if f == nil {
		return false
	}
	if _, ok := f.Props[name]; ok {
		return true
	}
	for _, c := range f.Props {
		if c.HasProperty(name) {
			return true
		}
	}
	return f.Items.HasProperty(name)
}

// References lists the reference kinds anywhere under f.
func (f *Field) References() []string {
	seen := map[string]bool{}
	var walk func(f *Field)
	walk = func(f *Field) {
		if f == nil {
			return
		}
		if f.Kind == KindReference {
			seen[f.RefKind] = true
		}
		for _, c := range f.Props {
			walk(c)
		}
		walk(f.Items)
	}
	walk(f)
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
