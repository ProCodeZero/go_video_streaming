package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeJWT(t *testing.T) {
	tests := []struct {
		name           string
		userUUID       uuid.UUID
		role           string
		secret         string
		verifySecret   string
		expireTime     time.Duration
		wantMakeError  bool
		wantValidError bool
	}{
		{
			name:           "successful case",
			userUUID:       uuid.New(),
			role:           "user",
			secret:         "secret1",
			verifySecret:   "secret1",
			expireTime:     2 * time.Minute,
			wantMakeError:  false,
			wantValidError: false,
		},
		{
			name:           "wrong secret key",
			userUUID:       uuid.New(),
			role:           "admin",
			secret:         "secret1",
			verifySecret:   "wrong-secret",
			expireTime:     2 * time.Minute,
			wantMakeError:  false,
			wantValidError: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := MakeJWT(tt.userUUID, tt.role, tt.secret, tt.expireTime)
			if (err != nil) != tt.wantMakeError {
				t.Errorf("MakeJWT() error = %v, wantMakeError %v", err, tt.wantMakeError)
			}
			if tt.wantMakeError {
				return
			}
			validatedID, validatedRole, err := ValidateJWT(token, tt.verifySecret)
			if (err != nil) != tt.wantValidError {
				t.Errorf("ValidateJWT() error = %v, wantValidError %v", err, tt.wantValidError)
			}
			if !tt.wantValidError && validatedID != tt.userUUID {
				t.Errorf("ValidateJWT() returned ID = %v, want %v", validatedID, tt.userUUID)
			}
			if !tt.wantValidError && validatedRole != tt.role {
				t.Errorf("ValidateJWT() returned Role = %v, want %v", validatedRole, tt.role)
			}
		})
	}
}

func TestValidateJWT_EdgeCases(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		secret    string
		wantError bool
	}{
		{"malformed token", "not.a.valid.token", "secret1", true},
		{"empty token", "", "secret1", true},
		{"expired token", "", "secret1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := tt.token
			if tt.name == "expired token" {
				var err error
				token, err = MakeJWT(uuid.New(), "user", tt.secret, 1*time.Millisecond)
				if err != nil {
					t.Fatalf("Failed to create test token: %v", err)
				}
				time.Sleep(10 * time.Millisecond)
			}
			_, _, err := ValidateJWT(token, tt.secret)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidateJWT() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestMakeJWT_ValidatesTokenStructure(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "admin", "test-secret", 1*time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() unexpected error = %v", err)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Errorf("MakeJWT() token should have 3 parts, got %d", len(parts))
	}
	if token == "" {
		t.Error("MakeJWT() returned empty token")
	}
}
