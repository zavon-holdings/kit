// Package mcptool is the MCP tool declaration a product's manifest carries
// (admin docs/roadmap/mcp.md §3), the rules every declaration is held to,
// and the wire of a tool call between core's gateway and a product.
//
// Core's gateway checks every manifest with Check at registration and again
// whenever it reads the registry; a product runs the same Check over its own
// declarations in its tests (and its classification guard), so a refusal is
// found in the product's CI rather than at PUT /api/workflows/manifest.
// The vectors in contract/mcp/tools are the rules written down.
//
// It holds no business logic of any service: it is what a declaration MAY
// say. Compiling the schemas to validate values, the redaction scan and the
// references are the gateway's.
package mcptool

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// The four classes (§3).
const (
	ClassRead    = "read"
	ClassDraft   = "draft"
	ClassWrite   = "write"
	ClassHandoff = "handoff"
)

// IssuerOrganisation is the one issuer the invoices family may reach: the
// organisation's own documents to ITS customers. Zavon's invoices to the
// organisation are never a tool's (rule 2).
const IssuerOrganisation = "organisation"

// FamilyInvoices is the named exception to the billing deny-list.
const FamilyInvoices = "invoices"

// ToolSpec is one tool as a manifest declares it. Declared, never inferred.
type ToolSpec struct {
	Name         string          `json:"name"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	Family       string          `json:"family"`
	Class        string          `json:"class"`
	Permission   string          `json:"permission"`
	InputSchema  json.RawMessage `json:"input_schema"`
	OutputSchema json.RawMessage `json:"output_schema,omitempty"`
	// Path is the product's signed route, appended to the manifest's
	// base_url. Absent for a handoff and for core's own tools.
	Path string `json:"path,omitempty"`
	// Handoff is a handoff's console address and its sentence.
	Handoff *Handoff `json:"handoff,omitempty"`
	// Confirm marks a write as destructive, so a client asks its person.
	Confirm bool `json:"confirm,omitempty"`
	// Issuer is required for the invoices family and must be
	// "organisation".
	Issuer string `json:"issuer,omitempty"`
}

// Handoff is where a person does what a tool will not.
type Handoff struct {
	Title string `json:"title"`
	// URL is an https template; {tenant} is the organisation's slug and
	// any other {name} is a string input of the same name.
	URL string `json:"url"`
	Why string `json:"why"`
}

// Origin says who declares a tool: core's own (in process) or a product's
// manifest, whose tools must sit in the manifest's namespace.
type Origin struct {
	InProcess bool
	// Namespaces are the manifest's own namespaces.
	Namespaces []string
	// ConsoleHosts are the hosts a handoff may point at: the product's own
	// console and Accounts. Empty is not checked (core's own tools).
	ConsoleHosts []string
}

func hostIn(h string, hosts []string) bool {
	for _, x := range hosts {
		if strings.EqualFold(h, x) {
			return true
		}
	}
	return false
}

var (
	toolName   = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}\.[a-z][a-z0-9_]{0,63}$`)
	familyName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}(\.[a-z][a-z0-9_]{0,31})?$`)
	// app:resource:verb, or {app}:workflow:verb for core's workflow tools.
	permission = regexp.MustCompile(`^(\{app\}|[a-z][a-z0-9-]{0,31}):[a-z][a-z0-9_-]{0,47}:[a-z][a-z0-9_-]{0,31}$`)
	urlParam   = regexp.MustCompile(`\{([a-z_]+)\}`)
)

// Reserved namespaces a product manifest may not declare tools in: core's
// own tools live there.
var reservedNamespaces = map[string]bool{"workflows": true, "core": true, "zavon": true, "mcp": true,
	// Core's own families' tools (admin M-5, M-5b): the CRM, the
	// organisation's own invoices, reminders. A product's tool may sit in one
	// of these FAMILIES (reach.pipeline_value is family crm); only the
	// namespace is core's.
	"crm": true, "invoices": true, "reminders": true}

// billingWords are the namespaces and words of what Zavon bills the
// organisation (§4 rule 2). A tool whose name, family, path or permission
// carries one is refused whole, at registration and at call time. Matched
// as whole words (split on . : / _ - and spaces), so "packed" is not "pack".
var billingWords = map[string]bool{
	"billing": true, "pricing": true, "price": true, "prices": true, "priced": true,
	"payout": true, "payouts": true, "topup": true, "credit": true, "credits": true,
	"plan": true, "plans": true, "subscription": true, "subscriptions": true,
	"fee": true, "fees": true, "usage": true, "quota": true, "balance": true,
	"bank": true, "pack": true, "packs": true, "proration": true, "charge": true, "charges": true,
}

// explicitOnly are permissions no tool may require: what they open is a
// reveal or a sealed value (§4 rule 1).
var explicitOnly = []string{"workflows:sensitive", "payouts", "integrations", "documents", "securelinks", "ai:topup"}

// BillingWord returns the first billing word in s, or "".
func BillingWord(s string) string {
	for _, w := range words(s) {
		if billingWords[w] {
			return w
		}
	}
	return ""
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
}

// Namespace is the part of a tool's name before the first dot.
func Namespace(name string) string {
	if i := strings.IndexByte(name, '.'); i > 0 {
		return name[:i]
	}
	return name
}

// App is the Accounts app a permission names ("" for {app}).
func App(permission string) string {
	app, _, _ := strings.Cut(permission, ":")
	if app == "{app}" {
		return ""
	}
	return app
}

// ErrRefused wraps every refusal, so a manifest PUT answers 422.
var ErrRefused = errors.New("mcp tool refused")

func refuse(t ToolSpec, format string, args ...any) error {
	name := t.Name
	if name == "" {
		name = "a tool"
	}
	return fmt.Errorf("%w: %s: %s", ErrRefused, name, fmt.Sprintf(format, args...))
}

// Check checks one declaration and walks its schemas. Every rule of §3
// and §4 that can be decided without calling the tool is decided here.
// It trims the declaration's fields and fills a handoff's output schema.
func Check(t *ToolSpec, o Origin) (*Checked, error) {
	t.Name, t.Family, t.Class = strings.TrimSpace(t.Name), strings.TrimSpace(t.Family), strings.TrimSpace(t.Class)
	t.Permission, t.Path = strings.TrimSpace(t.Permission), strings.TrimSpace(t.Path)
	if !toolName.MatchString(t.Name) {
		return nil, refuse(*t, "a tool's name is namespace.tool, lower case")
	}
	ns := Namespace(t.Name)
	if !o.InProcess {
		if reservedNamespaces[ns] {
			return nil, refuse(*t, "the namespace %s is core's own", ns)
		}
		mine := false
		for _, n := range o.Namespaces {
			mine = mine || n == ns
		}
		if !mine {
			return nil, refuse(*t, "a manifest declares tools in its own namespace only")
		}
	}
	if strings.TrimSpace(t.Title) == "" || strings.TrimSpace(t.Description) == "" {
		return nil, refuse(*t, "a tool has a title and a description written for a model")
	}
	if len(t.Description) > 1500 || len(t.Title) > 80 {
		return nil, refuse(*t, "a title is at most 80 characters and a description 1500")
	}
	if !familyName.MatchString(t.Family) {
		return nil, refuse(*t, "a family is one or two lower-case words joined by a dot")
	}
	switch t.Class {
	case ClassRead, ClassDraft, ClassWrite, ClassHandoff:
	default:
		return nil, refuse(*t, "a class is read, draft, write or handoff")
	}
	if !permission.MatchString(t.Permission) {
		return nil, refuse(*t, "a permission is app:resource:verb, the one the console checks")
	}
	if strings.HasPrefix(t.Permission, "{app}") && !o.InProcess {
		return nil, refuse(*t, "a product's tool names its own app in its permission")
	}
	for _, p := range explicitOnly {
		if t.Permission == p || strings.HasPrefix(t.Permission, p+":") {
			return nil, refuse(*t, "%s opens a reveal or a sealed value, which no tool may", t.Permission)
		}
	}
	// The billing deny-list, refused whole (§4, rule 2).
	for _, field := range []string{t.Name, t.Family, t.Path, t.Permission} {
		if w := BillingWord(field); w != "" {
			return nil, refuse(*t, "%q is what Zavon bills the organisation; no tool reads or changes it", w)
		}
	}
	// The invoices family is the organisation's own invoicing, by issuer.
	if t.Family == FamilyInvoices || strings.HasPrefix(t.Family, FamilyInvoices+".") {
		if t.Issuer != IssuerOrganisation {
			return nil, refuse(*t, "the invoices family reaches only the organisation's own invoices (issuer \"organisation\")")
		}
	} else if t.Issuer != "" {
		return nil, refuse(*t, "only the invoices family names an issuer")
	}
	if t.Class == ClassHandoff {
		if t.Handoff == nil {
			return nil, refuse(*t, "a handoff names the console address a person goes to")
		}
		if t.Path != "" || t.Confirm {
			return nil, refuse(*t, "a handoff answers a link and does nothing else: no path, nothing to confirm")
		}
		if err := checkHandoff(*t, o); err != nil {
			return nil, err
		}
	} else {
		if t.Handoff != nil {
			return nil, refuse(*t, "only a handoff carries a console address")
		}
		if !o.InProcess {
			if !strings.HasPrefix(t.Path, "/") || strings.Contains(t.Path, "..") || strings.Contains(t.Path, "//") {
				return nil, refuse(*t, "a path is appended to base_url and starts with /")
			}
		} else if t.Path != "" {
			return nil, refuse(*t, "core's own tools run in process and have no path")
		}
	}
	if t.Confirm && t.Class != ClassWrite {
		return nil, refuse(*t, "only a write is marked for confirmation")
	}
	in, err := Walk(t.InputSchema, Input)
	if err != nil {
		return nil, refuse(*t, "input_schema: %v", err)
	}
	if t.Class == ClassHandoff {
		if len(t.OutputSchema) != 0 {
			return nil, refuse(*t, "a handoff's answer is the gateway's {title, url, why}; it declares no output schema")
		}
		t.OutputSchema = HandoffOutputSchema
	}
	out, err := Walk(t.OutputSchema, Output)
	if err != nil {
		return nil, refuse(*t, "output_schema: %v", err)
	}
	// A handoff answers the gateway's link and no invoice, so only a tool
	// that answers one carries its issuer (it still names its own, above).
	if (t.Family == FamilyInvoices || strings.HasPrefix(t.Family, FamilyInvoices+".")) && t.Class != ClassHandoff && !out.HasProperty("issuer") {
		return nil, refuse(*t, "an invoices tool's answer carries each invoice's issuer, so the gateway can check it on every call")
	}
	if t.Class == ClassHandoff {
		for _, m := range urlParam.FindAllStringSubmatch(t.Handoff.URL, -1) {
			if m[1] == "tenant" {
				continue
			}
			if f := in.Field(m[1]); f == nil || f.Kind != KindReference && f.Type != "string" {
				return nil, refuse(*t, "the handoff address names {%s}, which is not one of its string inputs", m[1])
			}
		}
	}
	return &Checked{Spec: *t, In: in, Out: out}, nil
}

func checkHandoff(t ToolSpec, o Origin) error {
	h := t.Handoff
	if strings.TrimSpace(h.Title) == "" || strings.TrimSpace(h.Why) == "" {
		return refuse(t, "a handoff says what the screen is and why a person does this there")
	}
	host, _, _ := strings.Cut(strings.TrimPrefix(h.URL, "https://"), "/")
	if strings.Contains(host, "{") {
		return refuse(t, "a handoff's host is fixed; only its path is filled in")
	}
	u, err := url.Parse(urlParam.ReplaceAllString(h.URL, "x"))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return refuse(t, "a handoff's address is an https console address")
	}
	if len(o.ConsoleHosts) > 0 && !hostIn(u.Hostname(), o.ConsoleHosts) {
		return refuse(t, "a handoff points at a Zavon console (%s), not %s", strings.Join(o.ConsoleHosts, ", "), u.Hostname())
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return refuse(t, "a handoff's address carries no query or fragment")
	}
	return nil
}

// HandoffOutputSchema is every handoff's answer: a link and a sentence.
var HandoffOutputSchema = json.RawMessage(`{"type":"object","additionalProperties":false,
 "required":["title","url","why"],
 "properties":{"title":{"type":"string","x-zavon-type":"content"},
  "url":{"type":"string","x-zavon-type":"console-url"},
  "why":{"type":"string","x-zavon-type":"content"}}}`)

// Checked is a declaration that passed Check, with its schemas' fields.
type Checked struct {
	Spec ToolSpec
	In   *Field
	Out  *Field
}
