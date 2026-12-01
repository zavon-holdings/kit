package mcptool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Vector is one file of contract/mcp/tools: a declaration, where it comes
// from, and whether Check accepts it or the words its refusal must carry.
// Core runs every vector in its CI against the kit it vendors, and a product
// may run them too: a rule changed on one side and not the other fails.
type Vector struct {
	Name   string          `json:"-"`
	About  string          `json:"about"`
	Origin VectorOrigin    `json:"origin"`
	Tool   json.RawMessage `json:"tool"`
	Valid  bool            `json:"valid,omitempty"`
	// Refused is a phrase the refusal must contain.
	Refused string `json:"refused,omitempty"`
}

// VectorOrigin is Origin as a vector writes it.
type VectorOrigin struct {
	InProcess    bool     `json:"in_process,omitempty"`
	Namespaces   []string `json:"namespaces"`
	ConsoleHosts []string `json:"console_hosts"`
}

// LoadVectors reads every vector in dir (contract/mcp/tools), sorted.
func LoadVectors(dir string) ([]Vector, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	out := make([]Vector, 0, len(names))
	for _, n := range names {
		raw, err := os.ReadFile(n)
		if err != nil {
			return nil, err
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		var v Vector
		if err := dec.Decode(&v); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(n), err)
		}
		v.Name = strings.TrimSuffix(filepath.Base(n), ".json")
		if v.Valid == (v.Refused != "") {
			return nil, fmt.Errorf("%s: a vector is valid or names its refusal, not both or neither", v.Name)
		}
		out = append(out, v)
	}
	return out, nil
}

// Run checks one vector with check (Check, or a gateway's own validation
// that calls it) and answers what went wrong, or nil.
func (v Vector) Run(check func(*ToolSpec, Origin) error) error {
	dec := json.NewDecoder(bytes.NewReader(v.Tool))
	dec.DisallowUnknownFields()
	var t ToolSpec
	if err := dec.Decode(&t); err != nil {
		return fmt.Errorf("%s: the declaration does not decode strictly: %w", v.Name, err)
	}
	err := check(&t, Origin{InProcess: v.Origin.InProcess, Namespaces: v.Origin.Namespaces, ConsoleHosts: v.Origin.ConsoleHosts})
	switch {
	case v.Valid && err != nil:
		return fmt.Errorf("%s (%s): refused: %v", v.Name, v.About, err)
	case !v.Valid && err == nil:
		return fmt.Errorf("%s (%s): accepted, want a refusal saying %q", v.Name, v.About, v.Refused)
	case !v.Valid && !strings.Contains(err.Error(), v.Refused):
		return fmt.Errorf("%s: refused with %q, want it to say %q", v.Name, err, v.Refused)
	}
	return nil
}
