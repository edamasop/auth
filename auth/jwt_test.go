package auth

import (
	"testing"
	"time"
)

func TestManagerIssueAndParse(t *testing.T) {
	tests := []struct {
		name      string
		secret    string
		parseWith string
		tokenTTL  time.Duration
		wantErr   bool
		wantUser  int64
		wantRole  string
	}{
		{
			name:      "valid customer token",
			secret:    "test-secret",
			parseWith: "test-secret",
			tokenTTL:  time.Hour,
			wantUser:  42,
			wantRole:  RoleCustomer,
		},
		{
			name:      "wrong secret is rejected",
			secret:    "test-secret",
			parseWith: "other-secret",
			tokenTTL:  time.Hour,
			wantErr:   true,
		},
		{
			name:      "expired token is rejected",
			secret:    "test-secret",
			parseWith: "test-secret",
			tokenTTL:  -time.Minute,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			issuer := NewManager(tt.secret, tt.tokenTTL)
			token, err := issuer.Issue(42, "user@example.com", RoleCustomer)
			if err != nil {
				t.Fatalf("issue: %v", err)
			}

			claims, err := NewManager(tt.parseWith, time.Hour).Parse(token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parse error mismatch: %v", err)
			}
			if tt.wantErr {
				return
			}
			if claims.UserID != tt.wantUser || claims.Role != tt.wantRole {
				t.Fatalf("claims mismatch: %#v", claims)
			}
		})
	}
}
