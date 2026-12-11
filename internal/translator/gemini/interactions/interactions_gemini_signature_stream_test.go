package interactions

import (
	"context"
	"testing"

	"github.com/MoeForge/moego/ojson"
)

// A thought signature must survive visible text and land on the following
// functionCall part. It must not be emitted as an empty thought part, which
// also causes Gemini clients to hide the plain text part.
func TestInteractionsGeminiStreamSignatureStaysOnFunctionCall(t *testing.T) {
	tests := []struct {
		name   string
		events []string
	}{
		{
			name: "signature on thought step start",
			events: []string{
				`data: {"interaction":{"id":"i1","model":"gemini-test"},"event_type":"interaction.created"}`,
				`data: {"index":0,"step":{"type":"thought","signature":"sig_tool"},"event_type":"step.start"}`,
				`data: {"index":0,"delta":{"type":"text","text":"I will explore /app"},"event_type":"step.delta"}`,
				`data: {"index":1,"step":{"type":"function_call","id":"call_1","name":"Bash","arguments":{}},"event_type":"step.start"}`,
				`data: {"index":1,"delta":{"type":"arguments_delta","arguments":"{\"command\":\"ls /app\"}"},"event_type":"step.delta"}`,
				`data: {"interaction":{"id":"i1","status":"requires_action","model":"gemini-test"},"event_type":"interaction.completed"}`,
			},
		},
		{
			name: "signature from thought_signature delta",
			events: []string{
				`data: {"interaction":{"id":"i1","model":"gemini-test"},"event_type":"interaction.created"}`,
				`data: {"index":0,"step":{"type":"thought"},"event_type":"step.start"}`,
				`data: {"index":0,"delta":{"type":"thought_signature","signature":"sig_tool"},"event_type":"step.delta"}`,
				`data: {"index":0,"delta":{"type":"text","text":"I will explore /app"},"event_type":"step.delta"}`,
				`data: {"index":1,"step":{"type":"function_call","id":"call_1","name":"Bash","arguments":{}},"event_type":"step.start"}`,
				`data: {"index":1,"delta":{"type":"arguments_delta","arguments":"{\"command\":\"ls /app\"}"},"event_type":"step.delta"}`,
				`data: {"interaction":{"id":"i1","status":"requires_action","model":"gemini-test"},"event_type":"interaction.completed"}`,
			},
		},
		{
			name: "signature arrives after arguments_delta",
			events: []string{
				`data: {"interaction":{"id":"i1","model":"gemini-test"},"event_type":"interaction.created"}`,
				`data: {"index":0,"step":{"type":"thought"},"event_type":"step.start"}`,
				`data: {"index":0,"delta":{"type":"text","text":"I will explore /app"},"event_type":"step.delta"}`,
				`data: {"index":1,"step":{"type":"function_call","id":"call_1","name":"Bash","arguments":{}},"event_type":"step.start"}`,
				`data: {"index":1,"delta":{"type":"arguments_delta","arguments":"{\"command\":\"ls /app\"}"},"event_type":"step.delta"}`,
				`data: {"index":0,"delta":{"type":"thought_signature","signature":"sig_tool"},"event_type":"step.delta"}`,
				`data: {"interaction":{"id":"i1","status":"requires_action","model":"gemini-test"},"event_type":"interaction.completed"}`,
			},
		},
		{
			name: "signature fragments accumulate before the call flushes",
			events: []string{
				`data: {"interaction":{"id":"i1","model":"gemini-test"},"event_type":"interaction.created"}`,
				`data: {"index":0,"step":{"type":"thought"},"event_type":"step.start"}`,
				`data: {"index":0,"delta":{"type":"text","text":"I will explore /app"},"event_type":"step.delta"}`,
				`data: {"index":1,"step":{"type":"function_call","id":"call_1","name":"Bash","arguments":{}},"event_type":"step.start"}`,
				`data: {"index":1,"delta":{"type":"arguments_delta","arguments":"{\"command\":\"ls /app\"}"},"event_type":"step.delta"}`,
				`data: {"index":0,"delta":{"type":"thought_signature","signature":"sig_" },"event_type":"step.delta"}`,
				`data: {"index":0,"delta":{"type":"thought_signature","signature":"tool"},"event_type":"step.delta"}`,
				`data: {"interaction":{"id":"i1","status":"requires_action","model":"gemini-test"},"event_type":"interaction.completed"}`,
			},
		},
		{
			name: "signature arrives on a late thought step",
			events: []string{
				`data: {"interaction":{"id":"i1","model":"gemini-test"},"event_type":"interaction.created"}`,
				`data: {"index":0,"step":{"type":"thought"},"event_type":"step.start"}`,
				`data: {"index":0,"delta":{"type":"text","text":"I will explore /app"},"event_type":"step.delta"}`,
				`data: {"index":1,"step":{"type":"function_call","id":"call_1","name":"Bash","arguments":{}},"event_type":"step.start"}`,
				`data: {"index":1,"delta":{"type":"arguments_delta","arguments":"{\"command\":\"ls /app\"}"},"event_type":"step.delta"}`,
				`data: {"index":2,"step":{"type":"thought","signature":"sig_tool"},"event_type":"step.start"}`,
				`data: {"interaction":{"id":"i1","status":"requires_action","model":"gemini-test"},"event_type":"interaction.completed"}`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var param any
			var textParts int
			var functionSignature string
			var standaloneSignatureParts int

			for _, event := range tt.events {
				outputs := ConvertInteractionsResponseToGemini(context.Background(), "gemini-test", nil, nil, []byte(event), &param)
				for _, out := range outputs {
					parts := ojson.GetBytesNoCopy(out, "candidates.0.content.parts").Array()
					for _, part := range parts {
						if part.Get("text").String() == "I will explore /app" {
							textParts++
							if part.Get("thought").Bool() {
								t.Fatalf("visible text was marked as thought: %s", out)
							}
							if part.Get("thoughtSignature").Exists() {
								t.Fatalf("visible text carried the tool signature: %s", out)
							}
						}
						if part.Get("functionCall").Exists() {
							functionSignature = part.Get("thoughtSignature").String()
						}
						if part.Get("thought").Bool() && part.Get("text").String() == "" && part.Get("thoughtSignature").Exists() {
							standaloneSignatureParts++
						}
					}
				}
			}

			if textParts != 1 {
				t.Fatalf("visible text parts = %d, want 1", textParts)
			}
			if functionSignature != "sig_tool" {
				t.Fatalf("functionCall thoughtSignature = %q, want sig_tool", functionSignature)
			}
			if standaloneSignatureParts != 0 {
				t.Fatalf("standalone empty thought signature parts = %d, want 0", standaloneSignatureParts)
			}
		})
	}
}
