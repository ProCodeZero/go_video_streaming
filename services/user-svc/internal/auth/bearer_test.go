package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {
	tests := []struct {
		name       string
		headers    http.Header
		wantToken  string
		wantErr    bool
		errMessage string
	}{
		{
			name: "Valid Bearer Token",
			headers: func() http.Header {
				h := make(http.Header)
				h.Set("Authorization", "Bearer mysecrettoken123")
				return h
			}(),
			wantToken:  "mysecrettoken123",
			wantErr:    false,
			errMessage: "",
		},
		{
			name:       "Missing Authorization Header",
			headers:    make(http.Header),
			wantToken:  "",
			wantErr:    true,
			errMessage: "Authorization header was not found",
		},
		{
			name: "Empty Authorization Header Value",
			headers: func() http.Header {
				h := make(http.Header)
				h.Set("Authorization", "")
				return h
			}(),
			wantToken:  "",
			wantErr:    true,
			errMessage: "Authorization header was not found",
		},
		{
			name: "Double Bearer Prefix",
			headers: func() http.Header {
				h := make(http.Header)
				h.Set("Authorization", "Bearer Bearer token")
				return h
			}(),
			wantToken:  "",
			wantErr:    true,
			errMessage: "Cannot cut 'Bearer ' prefix",
		},
		{
			name: "Token Contains Bearer String Inside",
			headers: func() http.Header {
				h := make(http.Header)
				// After trimming prefix, result is "token_with_Bearer_inside"
				// This does NOT contain "Bearer " (with space), so it should pass
				h.Set("Authorization", "Bearer token_with_Bearer_inside")
				return h
			}(),
			wantToken:  "token_with_Bearer_inside",
			wantErr:    false,
			errMessage: "",
		},
		{
			name: "Case Sensitive Bearer (lowercase)",
			headers: func() http.Header {
				h := make(http.Header)
				// TrimPrefix is case-sensitive, so "Bearer " is not trimmed
				h.Set("Authorization", "bearer mytoken")
				return h
			}(),
			wantToken:  "bearer mytoken",
			wantErr:    false,
			errMessage: "",
		},
		{
			name: "Non-Bearer Scheme (e.g. Basic)",
			headers: func() http.Header {
				h := make(http.Header)
				h.Set("Authorization", "Basic username:password")
				return h
			}(),
			// Note: Based on the current implementation logic, this will not error
			// because TrimPrefix fails silently and Contains returns false.
			wantToken:  "Basic username:password",
			wantErr:    false,
			errMessage: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotToken, err := GetBearerToken(tt.headers)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetBearerToken() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				if err == nil || err.Error() != tt.errMessage {
					t.Errorf("GetBearerToken() error message = %v, want %v", err, tt.errMessage)
				}
			} else {
				if gotToken != tt.wantToken {
					t.Errorf("GetBearerToken() gotToken = %v, want %v", gotToken, tt.wantToken)
				}
			}
		})
	}
}
