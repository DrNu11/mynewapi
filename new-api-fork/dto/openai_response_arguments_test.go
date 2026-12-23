package dto

import (
	"encoding/json"
	"testing"
)

func TestFunctionResponseAcceptsObjectArguments(t *testing.T) {
	var got FunctionResponse
	if err := json.Unmarshal([]byte(`{"name":"Bash","arguments":{"command":"echo hello"}}`), &got); err != nil {
		t.Fatalf("object arguments must unmarshal: %v", err)
	}
	if got.Name != "Bash" {
		t.Fatalf("name=%q", got.Name)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(got.Arguments), &parsed); err != nil {
		t.Fatalf("coerced arguments not JSON: %v raw=%q", err, got.Arguments)
	}
	if parsed["command"] != "echo hello" {
		t.Fatalf("command=%#v raw=%q", parsed, got.Arguments)
	}
}

func TestFunctionResponseAcceptsStringArguments(t *testing.T) {
	var got FunctionResponse
	if err := json.Unmarshal([]byte(`{"name":"Bash","arguments":"{\"command\":\"echo hello\"}"}`), &got); err != nil {
		t.Fatalf("string arguments must unmarshal: %v", err)
	}
	if got.Arguments != `{"command":"echo hello"}` {
		t.Fatalf("got %q", got.Arguments)
	}
}
