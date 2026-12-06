package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCORSAllowsSameOriginAndConfiguredOriginsOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://frontend.example.test")
	router := gin.New()
	router.Use(CORS())
	router.GET("/ping", func(c *gin.Context) { c.Status(http.StatusOK) })

	tests := []struct {
		name   string
		origin string
		host   string
		want   int
	}{
		{name: "same origin", origin: "http://school.test", host: "school.test", want: http.StatusOK},
		{name: "configured origin", origin: "https://frontend.example.test", host: "school.test", want: http.StatusOK},
		{name: "unconfigured origin", origin: "https://untrusted.example.test", host: "school.test", want: http.StatusForbidden},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/ping", nil)
			request.Host = tt.host
			request.Header.Set("Origin", tt.origin)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != tt.want {
				t.Fatalf("status = %d, want %d", response.Code, tt.want)
			}
		})
	}
}
