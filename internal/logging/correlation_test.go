package logging

import (
	"net/http"
	"strings"
	"testing"
)

func headerWith(values map[string]string) http.Header {
	headers := make(http.Header, len(values))
	for key, value := range values {
		headers.Set(key, value)
	}
	return headers
}

func TestExtractMRRequestID(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
	}{
		{
			name:    "request id wins over client request id",
			headers: headerWith(map[string]string{"X-Request-ID": "req-primary", "X-Client-Request-Id": "req-client"}),
			want:    "req-primary",
		},
		{
			name:    "client request id fallback",
			headers: headerWith(map[string]string{"X-Client-Request-Id": "req-client"}),
			want:    "req-client",
		},
		{
			name:    "canonical request id spelling",
			headers: headerWith(map[string]string{"X-Request-Id": "req-id"}),
			want:    "req-id",
		},
		{
			name:    "trimmed",
			headers: headerWith(map[string]string{"X-Request-ID": "  req-trimmed  "}),
			want:    "req-trimmed",
		},
		{
			name:    "control character rejected",
			headers: headerWith(map[string]string{"X-Request-ID": "bad\nvalue"}),
			want:    "",
		},
		{
			name:    "oversized rejected",
			headers: headerWith(map[string]string{"X-Request-ID": strings.Repeat("a", maxClientCorrelationIDLength+1)}),
			want:    "",
		},
		{
			name:    "invalid utf8 rejected",
			headers: headerWith(map[string]string{"X-Request-ID": string([]byte{0xff})}),
			want:    "",
		},
		{
			name:    "nil headers",
			headers: nil,
			want:    "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ExtractMRRequestID(test.headers); got != test.want {
				t.Fatalf("ExtractMRRequestID() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestExtractMRSessionID(t *testing.T) {
	tests := []struct {
		name    string
		headers http.Header
		want    string
	}{
		{
			name:    "conversation id wins over session id",
			headers: headerWith(map[string]string{"x-conversation-id": "conv-1", "X-Session-Id": "sess-1"}),
			want:    "conv-1",
		},
		{
			name:    "session id fallback",
			headers: headerWith(map[string]string{"X-Session-Id": "sess-1"}),
			want:    "sess-1",
		},
		{
			name:    "missing headers",
			headers: headerWith(map[string]string{"X-Request-ID": "req-only"}),
			want:    "",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := ExtractMRSessionID(test.headers); got != test.want {
				t.Fatalf("ExtractMRSessionID() = %q, want %q", got, test.want)
			}
		})
	}
}
