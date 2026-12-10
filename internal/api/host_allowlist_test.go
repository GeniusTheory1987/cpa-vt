package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHostAllowlistMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(hostAllowlistMiddleware(map[string]struct{}{
		"allowed.example": {},
		"172.16.48.80":    {},
	}))
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	cases := []struct {
		name string
		host string
		want int
	}{
		{name: "allowed", host: "allowed.example", want: http.StatusOK},
		{name: "allowed with port", host: "allowed.example:443", want: http.StatusOK},
		{name: "allowed trailing dot", host: "allowed.example.", want: http.StatusOK},
		{name: "health check ip", host: "172.16.48.80", want: http.StatusOK},
		{name: "old domain", host: "old.example", want: http.StatusForbidden},
		{name: "unknown ip", host: "192.0.2.1:3000", want: http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = tc.host
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

func TestHostAllowlistFromEnvEmptyDisables(t *testing.T) {
	t.Setenv("CPA_ALLOWED_HOSTS", " ")
	if allowed := hostAllowlistFromEnv(); allowed != nil {
		t.Fatalf("expected nil allowlist, got %v", allowed)
	}
}
