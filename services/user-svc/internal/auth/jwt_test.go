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
		secret         string
		verifySecret   string
		expireTime     time.Duration
		wantMakeError  bool
		wantValidError bool
	}{
		{
			name:           "successful case",
			userUUID:       uuid.New(),
			secret:         "secret1",
			verifySecret:   "secret1",
			expireTime:     2 * time.Minute,
			wantMakeError:  false,
			wantValidError: false,
		},
		{
			name:           "wrong secret key",
			userUUID:       uuid.New(),
			secret:         "secret1",
			verifySecret:   "wrong-secret",
			expireTime:     2 * time.Minute,
			wantMakeError:  false, // MakeJWT succeeds
			wantValidError: true,  // ValidateJWT fails
		},
		{
			name:           "uuid nil is valid",
			userUUID:       uuid.Nil,
			secret:         "secret1",
			verifySecret:   "secret1",
			expireTime:     2 * time.Minute,
			wantMakeError:  false, // MakeJWT succeeds (uuid.Nil is still a valid UUID)
			wantValidError: false, // ValidateJWT succeeds
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test MakeJWT
			token, err := MakeJWT(tt.userUUID, tt.secret, tt.expireTime)
			if (err != nil) != tt.wantMakeError {
				t.Errorf("MakeJWT() error = %v, wantMakeError %v", err, tt.wantMakeError)
			}

			// Skip validation if MakeJWT failed
			if tt.wantMakeError {
				return
			}

			// Test ValidateJWT
			validatedID, err := ValidateJWT(token, tt.verifySecret)
			if (err != nil) != tt.wantValidError {
				t.Errorf("ValidateJWT() error = %v, wantValidError %v", err, tt.wantValidError)
			}

			// If validation succeeded, check the UUID matches
			if !tt.wantValidError && validatedID != tt.userUUID {
				t.Errorf("ValidateJWT() returned ID = %v, want %v", validatedID, tt.userUUID)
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
		{
			name:      "malformed token",
			token:     "not.a.valid.token",
			secret:    "secret1",
			wantError: true,
		},
		{
			name:      "empty token",
			token:     "",
			secret:    "secret1",
			wantError: true,
		},
		{
			name:      "expired token",
			token:     "", // Will be set in test
			secret:    "secret1",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create expired token for the expiration test
			if tt.name == "expired token" {
				var err error
				tt.token, err = MakeJWT(uuid.New(), tt.secret, 1*time.Millisecond)
				if err != nil {
					t.Fatalf("Failed to create test token: %v", err)
				}
				time.Sleep(10 * time.Millisecond) // Wait for expiration
			}

			_, err := ValidateJWT(tt.token, tt.secret)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidateJWT() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestMakeJWT_ValidatesTokenStructure(t *testing.T) {
	token, err := MakeJWT(uuid.New(), "test-secret", 1*time.Hour)
	if err != nil {
		t.Fatalf("MakeJWT() unexpected error = %v", err)
	}

	// JWT should have 3 parts separated by dots
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Errorf("MakeJWT() token should have 3 parts, got %d", len(parts))
	}

	// Token should not be empty
	if token == "" {
		t.Error("MakeJWT() returned empty token")
	}
}
