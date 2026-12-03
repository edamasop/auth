package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMiddleware(t *testing.T) {
	manager := NewManager("test-secret", time.Hour)
	token, err := manager.Issue(42, "user@example.com", RoleAdmin)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		header     string
		skip       bool
		wantStatus int
		wantClaims bool
	}{
		{name: "valid token", header: "Bearer " + token, wantStatus: http.StatusOK, wantClaims: true},
		{name: "missing token", wantStatus: http.StatusUnauthorized},
		{name: "malformed token", header: "Bearer broken", wantStatus: http.StatusUnauthorized},
		{name: "public path", skip: true, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotClaims bool
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, gotClaims = ClaimsFromContext(r.Context())
				w.WriteHeader(http.StatusOK)
			})

			var handler http.Handler = manager.Middleware(func(*http.Request) bool { return tt.skip }, next)
			request := httptest.NewRequest(http.MethodGet, "/v1/orders", nil)
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus {
				t.Fatalf("status: got %d want %d", recorder.Code, tt.wantStatus)
			}
			if gotClaims != tt.wantClaims {
				t.Fatalf("claims: got %v want %v", gotClaims, tt.wantClaims)
			}
		})
	}
}
