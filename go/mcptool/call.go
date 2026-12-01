package mcptool

import "encoding/json"

/*
The wire of a tool call (admin docs/roadmap/mcp.md §8). Core's gateway calls
a product's tool as it calls a workflow action: POST {base_url}{path}, signed
with the app's callback secret (webhooksig), with a Call as the body. The
product answers 200 with an Answer, or 4xx with a Refusal; a refusal's words
are scanned like an answer, so they name nobody and quote no value.

The person is Actor.Sub, the Accounts subject. An AI client's token carries
no address; Email is filled by core from its own records (the permits
directory) and may be empty, so a product finds the person by subject
first. Neither ever goes back to the AI client.
*/

// Call is the body core sends a product's tool route.
type Call struct {
	Tool   string         `json:"tool"`
	Tenant string         `json:"tenant"`
	Client string         `json:"client,omitempty"`
	Actor  CallActor      `json:"actor"`
	Input  map[string]any `json:"input"`
}

// CallActor is the person a call runs as.
type CallActor struct {
	Sub   string `json:"sub"`
	Email string `json:"email,omitempty"`
	// Kind is "user".
	Kind string `json:"kind"`
	// Via is "mcp": what the product's own audit records ("via an AI client").
	Via string `json:"via"`
}

// Answer is a product's 200.
type Answer struct {
	Output json.RawMessage `json:"output"`
}

// Refusal is a product's 4xx: a code and a fixed sentence.
type Refusal struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

// ViaMCP is CallActor.Via for a call from the gateway.
const ViaMCP = "mcp"
