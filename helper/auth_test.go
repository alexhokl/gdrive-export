package helper

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestGetAuthSettings(t *testing.T) {
	tests := []struct {
		name        string
		values      map[string]any
		want        AuthSettings
		errContains string
	}{
		{name: "nothing configured", want: AuthSettings{Method: AuthUser}},
		{
			name:   "service account key",
			values: map[string]any{ServiceAccountKeyKey: "key.json"},
			want:   AuthSettings{Method: AuthServiceAccountKey, ServiceAccountKey: "key.json"},
		},
		{
			name:   "service account key with subject",
			values: map[string]any{ServiceAccountKeyKey: "key.json", SubjectKey: "user@example.com"},
			want:   AuthSettings{Method: AuthServiceAccountKey, ServiceAccountKey: "key.json", Subject: "user@example.com"},
		},
		{
			name:   "application default credentials",
			values: map[string]any{ApplicationDefaultCredentialsKey: true},
			want:   AuthSettings{Method: AuthApplicationDefault},
		},
		{
			name:        "key and application default credentials",
			values:      map[string]any{ServiceAccountKeyKey: "key.json", ApplicationDefaultCredentialsKey: true},
			errContains: "cannot be used together",
		},
		{
			name:        "subject without service account",
			values:      map[string]any{SubjectKey: "user@example.com"},
			errContains: "--subject requires",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			t.Cleanup(viper.Reset)
			for k, v := range tt.values {
				viper.Set(k, v)
			}

			got, err := GetAuthSettings()
			if tt.errContains != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errContains) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.errContains)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if *got != tt.want {
				t.Errorf("GetAuthSettings() = %+v, want %+v", *got, tt.want)
			}
		})
	}
}
