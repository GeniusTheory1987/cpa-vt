package interactions

import (
	"context"
	"testing"

	"github.com/MoeForge/moego/ojson"
)

// A thought signature that arrives after multiple parallel function calls
// belongs to the first call after the thought. Gemini leaves the sibling
// parallel calls unsigned; the signature must not move to the last call.
func TestInteractionsGeminiStreamParallelFunctionCallsSignature(t *testing.T) {
	events := []string{
		`data: {"interaction":{"id":"i1","model":"gemini-test"},"event_type":"interaction.created"}`,
		`data: {"index":0,"step":{"type":"thought"},"event_type":"step.start"}`,
		`data: {"index":0,"delta":{"type":"text","text":"I will explore /app"},"event_type":"step.delta"}`,
		`data: {"index":1,"step":{"type":"function_call","id":"call_1","name":"Bash","arguments":{}},"event_type":"step.start"}`,
		`data: {"index":1,"delta":{"type":"arguments_delta","arguments":"{\"command\":\"ls /app\"}"},"event_type":"step.delta"}`,
		`data: {"index":2,"step":{"type":"function_call","id":"call_2","name":"Read","arguments":{}},"event_type":"step.start"}`,
		`data: {"index":2,"delta":{"type":"arguments_delta","arguments":"{\"file_path\":\"/app/README.md\"}"},"event_type":"step.delta"}`,
		`data: {"index":0,"delta":{"type":"thought_signature","signature":"sig_parallel"},"event_type":"step.delta"}`,
		`data: {"interaction":{"id":"i1","status":"requires_action","model":"gemini-test"},"event_type":"interaction.completed"}`,
	}

	var param any
	callSignatures := map[string]string{}
	callCount := 0
	textParts := 0
	standaloneSignatureParts := 0

	for _, event := range events {
		outputs := ConvertInteractionsResponseToGemini(context.Background(), "gemini-test", nil, nil, []byte(event), &param)
		for _, out := range outputs {
			parts := ojson.GetBytesNoCopy(out, "candidates.0.content.parts").Array()
			for _, part := range parts {
				if part.Get("text").String() == "I will explore /app" {
					textParts++
				}
				if functionCall := part.Get("functionCall"); functionCall.Exists() {
					callCount++
					callSignatures[functionCall.Get("name").String()] = part.Get("thoughtSignature").String()
				}
				if part.Get("thought").Bool() && part.Get("text").String() == "" && part.Get("thoughtSignature").Exists() {
					standaloneSignatureParts++
				}
			}
		}
	}

	if callCount != 2 {
		t.Fatalf("function calls = %d, want 2", callCount)
	}
	if textParts != 1 {
		t.Fatalf("visible text parts = %d, want 1", textParts)
	}
	if got := callSignatures["Bash"]; got != "sig_parallel" {
		t.Fatalf("first parallel call thoughtSignature = %q, want sig_parallel", got)
	}
	if got := callSignatures["Read"]; got != "" {
		t.Fatalf("second parallel call thoughtSignature = %q, want empty", got)
	}
	if standaloneSignatureParts != 0 {
		t.Fatalf("standalone empty thought signature parts = %d, want 0", standaloneSignatureParts)
	}
}
