package logging

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

// maxClientCorrelationIDLength matches the usage detail column bound. Longer
// values are rejected instead of truncated so distinct IDs can never alias.
const maxClientCorrelationIDLength = 255

// mrRequestIDHeaders are the Alibaba-side request correlation headers in
// COALESCE order. X-Request-ID and X-Request-Id canonicalize to the same Go
// header name; keeping both documents the accepted spellings.
var mrRequestIDHeaders = []string{"X-Request-ID", "X-Client-Request-Id", "X-Request-Id"}

// mrSessionIDHeaders are the Alibaba-side session correlation headers.
var mrSessionIDHeaders = []string{"x-conversation-id", "X-Session-Id"}

// ExtractMRRequestID resolves the first non-empty MR request id header.
func ExtractMRRequestID(headers http.Header) string {
	return firstSanitizedHeader(headers, mrRequestIDHeaders)
}

// ExtractMRSessionID resolves the first non-empty MR session id header.
func ExtractMRSessionID(headers http.Header) string {
	return firstSanitizedHeader(headers, mrSessionIDHeaders)
}

func firstSanitizedHeader(headers http.Header, names []string) string {
	if headers == nil {
		return ""
	}
	for _, name := range names {
		if value := sanitizeClientCorrelationID(headers.Get(name)); value != "" {
			return value
		}
	}
	return ""
}

// sanitizeClientCorrelationID trims surrounding whitespace, rejects values
// containing control characters (CR/LF/tab/NUL) or invalid UTF-8, and rejects
// values longer than the usage detail column bound.
func sanitizeClientCorrelationID(raw string) string {
	if !utf8.ValidString(raw) {
		return ""
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	count := 0
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return ""
		}
		count++
		if count > maxClientCorrelationIDLength {
			return ""
		}
	}
	return trimmed
}
