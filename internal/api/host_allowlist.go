package api

import (
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// hostAllowlistFromEnv reads a comma-separated CPA_ALLOWED_HOSTS value. An
// empty value disables the allowlist so deployments that do not set it keep
// their current behavior.
func hostAllowlistFromEnv() map[string]struct{} {
	raw := strings.TrimSpace(os.Getenv("CPA_ALLOWED_HOSTS"))
	if raw == "" {
		return nil
	}
	allowed := make(map[string]struct{})
	for _, entry := range strings.Split(raw, ",") {
		host := normalizeHost(entry)
		if host != "" {
			allowed[host] = struct{}{}
		}
	}
	return allowed
}

func normalizeHost(raw string) string {
	host := strings.ToLower(strings.TrimSpace(raw))
	host = strings.TrimSuffix(host, ".")
	if host == "" {
		return ""
	}
	if parsed, _, err := net.SplitHostPort(host); err == nil {
		host = parsed
	}
	return strings.TrimSuffix(host, ".")
}

// hostAllowlistMiddleware rejects requests whose Host is not explicitly
// allowed. It is installed only when CPA_ALLOWED_HOSTS is non-empty.
func hostAllowlistMiddleware(allowed map[string]struct{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		host := normalizeHost(c.Request.Host)
		if _, ok := allowed[host]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "host not allowed"})
			return
		}
		c.Next()
	}
}
