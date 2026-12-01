package mcptool

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestContractVectors(t *testing.T) {
	vs, err := LoadVectors(filepath.Join("..", "..", "contract", "mcp", "tools"))
	if err != nil {
		t.Fatal(err)
	}
	if len(vs) < 40 {
		t.Fatalf("only %d vectors", len(vs))
	}
	valid := 0
	for _, v := range vs {
		if v.Valid {
			valid++
		}
		if err := v.Run(func(s *ToolSpec, o Origin) error {
			_, err := Check(s, o)
			if err != nil && !errors.Is(err, ErrRefused) {
				t.Errorf("%s: a refusal wraps ErrRefused: %v", v.Name, err)
			}
			return err
		}); err != nil {
			t.Error(err)
		}
	}
	if valid < 5 {
		t.Fatalf("only %d valid vectors", valid)
	}
}

func TestTheCallWireIsBySubject(t *testing.T) {
	// The address is optional on the wire: an AI client's token carries
	// none, and core fills it from its own records when it has one.
	c := Call{Tool: "reach.count_issues", Tenant: "demo", Actor: CallActor{Sub: "s1", Kind: "user", Via: ViaMCP}, Input: map[string]any{}}
	raw, err := jsonMarshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"tool":"reach.count_issues","tenant":"demo","actor":{"sub":"s1","kind":"user","via":"mcp"},"input":{}}`; string(raw) != want {
		t.Fatalf("got %s, want %s", raw, want)
	}
}
