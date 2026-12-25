package middleware

import (
	"testing"
)

func Test_isAllowedHost(t *testing.T) {
	tests := []struct {
		name         string
		host         string
		allowedHosts []string
		wantErr      bool
	}{
		{
			name:         "empty",
			host:         "example.com",
			allowedHosts: []string{},
			wantErr:      true,
		},
		{
			name:         "empty-with-port",
			host:         "example.com:80",
			allowedHosts: []string{},
			wantErr:      true,
		},
		{
			name:         "any",
			host:         "example.com",
			allowedHosts: []string{"*"},
			wantErr:      false,
		},
		{
			name:         "any-with-port",
			host:         "example.com:80",
			allowedHosts: []string{"*"},
			wantErr:      false,
		},
		{
			name:         "match-exact",
			host:         "example.com",
			allowedHosts: []string{"example.com"},
			wantErr:      false,
		},
		{
			name:         "match-exact-with-port",
			host:         "example.com:80",
			allowedHosts: []string{"example.com"},
			wantErr:      false,
		},
		{
			name:         "no-match",
			host:         "example.com",
			allowedHosts: []string{"somethingelse.com"},
			wantErr:      true,
		},
		{
			name:         "no-match-with-port",
			host:         "example.com:80",
			allowedHosts: []string{"somethingelse.com"},
			wantErr:      true,
		},
		{
			name:         "match-list",
			host:         "example.com",
			allowedHosts: []string{"example.com", "somethingelse.com"},
			wantErr:      false,
		},
		{
			name:         "match-list-with-port",
			host:         "example.com:80",
			allowedHosts: []string{"example.com", "somethingelse.com"},
			wantErr:      false,
		},
		{
			name:         "match-list-wildcard",
			host:         "www.example.com",
			allowedHosts: []string{"*.example.com", "somethingelse.com"},
			wantErr:      false,
		},
		{
			name:         "match-list-wildcard-with-port",
			host:         "www.example.com:80",
			allowedHosts: []string{"*.example.com", "somethingelse.com"},
			wantErr:      false,
		},
		{
			name:         "match-multi-level-subdomain",
			host:         "www.convoluted.example.com",
			allowedHosts: []string{"*.example.com"},
			wantErr:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotErr := checkAllowedHost(HostOnly(tt.host), tt.allowedHosts)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("isAllowedHost() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("isAllowedHost() succeeded unexpectedly")
			}
		})
	}
}
