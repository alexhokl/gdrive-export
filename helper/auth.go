package helper

import (
	"errors"

	"github.com/spf13/viper"
)

// Configuration keys selecting how to authenticate with Google; the root
// flags of the same names use "-" in place of "_".
const (
	ServiceAccountKeyKey             = "service_account_key"
	ApplicationDefaultCredentialsKey = "application_default_credentials"
	SubjectKey                       = "subject"
)

// AuthMethod is the way to authenticate with Google.
type AuthMethod int

const (
	// AuthUser uses the OAuth token saved by the login command.
	AuthUser AuthMethod = iota
	// AuthServiceAccountKey uses the JSON key file of a service account.
	AuthServiceAccountKey
	// AuthApplicationDefault uses Application Default Credentials.
	AuthApplicationDefault
)

// AuthSettings is the authentication configuration read from viper.
type AuthSettings struct {
	Method            AuthMethod
	ServiceAccountKey string
	Subject           string
}

// GetAuthSettings returns the authentication configuration from viper. A
// service account key or Application Default Credentials take precedence
// over the token saved by login.
func GetAuthSettings() (*AuthSettings, error) {
	settings := &AuthSettings{
		ServiceAccountKey: viper.GetString(ServiceAccountKeyKey),
		Subject:           viper.GetString(SubjectKey),
	}
	useDefault := viper.GetBool(ApplicationDefaultCredentialsKey)

	switch {
	case settings.ServiceAccountKey != "" && useDefault:
		return nil, errors.New("--service-account-key and --application-default-credentials cannot be used together")
	case settings.ServiceAccountKey != "":
		settings.Method = AuthServiceAccountKey
	case useDefault:
		settings.Method = AuthApplicationDefault
	default:
		settings.Method = AuthUser
	}

	if settings.Subject != "" && settings.Method == AuthUser {
		return nil, errors.New("--subject requires --service-account-key or --application-default-credentials")
	}
	return settings, nil
}
