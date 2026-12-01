package mcptool

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const closedIn = `{"type":"object","additionalProperties":false,"properties":{"stage":{"type":"string","x-zavon-type":"identifier","maxLength":40}}}`
const closedOut = `{"type":"object","additionalProperties":false,"properties":{"count":{"type":"integer"}}}`

func good() ToolSpec {
	return ToolSpec{Name: "reach.issue_count", Title: "Count Issues", Description: "How many issues.", Family: "reach.newsletters",
		Class: ClassRead, Permission: "reach:issue:read", Path: "/mcp/issues/count",
		InputSchema: json.RawMessage(closedIn), OutputSchema: json.RawMessage(closedOut)}
}

var product = Origin{Namespaces: []string{"reach"}, ConsoleHosts: []string{"reach.zavonpages.com", "login.zavonpages.com"}}

func TestAGoodToolValidates(t *testing.T) {
	s := good()
	if _, err := Check(&s, product); err != nil {
		t.Fatal(err)
	}
}

func refusedWith(t *testing.T, s ToolSpec, o Origin, want string) {
	t.Helper()
	_, err := Check(&s, o)
	if err == nil || !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), want) {
		t.Fatalf("%s: got %v, want a refusal saying %q", s.Name, err, want)
	}
}

func TestTheBillingDenyListIsRefusedWhole(t *testing.T) {
	for _, mut := range []func(*ToolSpec){
		func(s *ToolSpec) { s.Name = "reach.credits_left" },
		func(s *ToolSpec) { s.Family = "billing" },
		func(s *ToolSpec) { s.Path = "/api/pricing/plans" },
		func(s *ToolSpec) { s.Permission = "reach:subscription:edit" },
		func(s *ToolSpec) { s.Name = "reach.buy_email_pack" },
		func(s *ToolSpec) { s.Path = "/payouts/run" },
		func(s *ToolSpec) { s.Name = "reach.topup" },
	} {
		s := good()
		mut(&s)
		refusedWith(t, s, product, "Zavon bills")
	}
	// A word that merely contains one is not one.
	s := good()
	s.Name = "reach.packed_orders"
	if _, err := Check(&s, product); err != nil {
		t.Fatalf("packed is not pack: %v", err)
	}
}

func TestSchemasAreClosed(t *testing.T) {
	for _, schema := range []string{
		`{"type":"object","properties":{}}`,
		`{"type":"object","additionalProperties":true,"properties":{}}`,
		`{"type":"object","additionalProperties":false,"properties":{"x":{"type":"object","properties":{}}}}`,
		`{"type":"object","additionalProperties":false,"properties":{"x":{"anyOf":[{"type":"string"}]}}}`,
		`{"type":"object","additionalProperties":false,"properties":{"x":{"$ref":"#/defs/a"}}}`,
		`{"type":"object","additionalProperties":false,"patternProperties":{".*":{"type":"string"}}}`,
		`{"type":"object","additionalProperties":false,"properties":{"x":{"type":"array"}}}`,
	} {
		s := good()
		s.OutputSchema = json.RawMessage(schema)
		if _, err := Check(&s, product); err == nil {
			t.Errorf("open output schema accepted: %s", schema)
		}
		s = good()
		s.InputSchema = json.RawMessage(schema)
		if _, err := Check(&s, product); err == nil {
			t.Errorf("open input schema accepted: %s", schema)
		}
	}
}

func TestSecretsAndPeopleCannotBeDeclared(t *testing.T) {
	for _, kind := range []string{"secret", "sealed", "personal-id", "personal"} {
		for _, pos := range []string{"in", "out"} {
			s := good()
			schema := json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"v":{"type":"string","x-zavon-type":"` + kind + `"}}}`)
			if pos == "in" {
				s.InputSchema = schema
			} else {
				s.OutputSchema = schema
			}
			refusedWith(t, s, product, "no tool takes or returns one")
		}
	}
	for _, field := range []string{"email", "name", "phone", "id_number", "address", "date_of_birth", "assignee"} {
		s := good()
		s.InputSchema = json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"` + field + `":{"type":"string"}}}`)
		refusedWith(t, s, product, "is a person")
		s = good()
		s.OutputSchema = json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"` + field + `":{"type":"string"}}}`)
		refusedWith(t, s, product, "is a person")
	}
	// Published content may name somebody: it is already public.
	s := good()
	s.OutputSchema = json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"name":{"type":"string","x-zavon-type":"published-content"}}}`)
	if _, err := Check(&s, product); err != nil {
		t.Fatal(err)
	}
	// Zavon's money in an answer is refused; the organisation's own amount
	// needs its reason.
	s = good()
	s.OutputSchema = json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"credits":{"type":"integer"}}}`)
	refusedWith(t, s, product, "Zavon's money")
}

func TestExplicitOnlyPermissionsAreRefused(t *testing.T) {
	for _, p := range []string{"workflows:sensitive:read", "payouts:account:reveal", "integrations:secret:read"} {
		s := good()
		s.Permission = p
		_, err := Check(&s, product)
		if err == nil {
			t.Errorf("%s accepted", p)
		}
	}
}

func TestAHandoffHasAConsoleAddressAndNothingElse(t *testing.T) {
	s := good()
	s.Class, s.Path, s.OutputSchema = ClassHandoff, "", nil
	refusedWith(t, s, product, "console address")
	s.Handoff = &Handoff{Title: "Planning Center", URL: "https://reach.zavonpages.com/{tenant}/integrations/pco", Why: "A connection is made where its secret is typed."}
	if _, err := Check(&s, product); err != nil {
		t.Fatal(err)
	}
	s.Handoff.URL = "https://{tenant}.example.com/x"
	refusedWith(t, s, product, "host is fixed")
	s.Handoff.URL = "https://evil.example.com/x"
	refusedWith(t, s, product, "Zavon console")
	s.Handoff.URL = "http://reach.zavonpages.com/x"
	refusedWith(t, s, product, "https")
}

func TestTheInvoicesFamilyIsTheOrganisationsOwn(t *testing.T) {
	s := good()
	s.Name, s.Family, s.Permission = "reach.list_invoices", "invoices", "reach:invoice:read"
	s.OutputSchema = json.RawMessage(`{"type":"object","additionalProperties":false,"properties":{"issuer":{"type":"string","enum":["organisation"]}}}`)
	refusedWith(t, s, product, "issuer")
	s.Issuer = "zavon"
	refusedWith(t, s, product, "issuer")
	s.Issuer = IssuerOrganisation
	if _, err := Check(&s, product); err != nil {
		t.Fatal(err)
	}
	s.OutputSchema = json.RawMessage(closedOut)
	refusedWith(t, s, product, "carries each invoice's issuer")
}

func TestAProductToolStaysInItsNamespace(t *testing.T) {
	s := good()
	s.Name = "pages.count"
	refusedWith(t, s, product, "own namespace")
	s.Name = "workflows.count"
	refusedWith(t, s, Origin{Namespaces: []string{"workflows"}}, "core's own")
}
