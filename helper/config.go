package helper

import (
	"fmt"

	"github.com/alexhokl/helper/authhelper"
	"github.com/spf13/viper"
	"golang.org/x/oauth2"
)

// GetConfiguration returns the saved token and the OAuth configuration from
// viper.
func GetConfiguration() (token *oauth2.Token, oauthConfig *oauth2.Config, err error) {
	token, err = authhelper.LoadTokenFromViper()
	if err != nil {
		return
	}

	if token.AccessToken == "" || token.RefreshToken == "" {
		err = fmt.Errorf("please run command login first")
		return
	}

	oauthConfig = &oauth2.Config{
		ClientID:     viper.GetString("client_id"),
		ClientSecret: viper.GetString("client_secret"),
		RedirectURL:  viper.GetString("redirect_uri"),
		Scopes:       viper.GetStringSlice("scopes"),
		Endpoint: oauth2.Endpoint{
			AuthURL:  viper.GetString("auth_url"),
			TokenURL: viper.GetString("token_url"),
		},
	}

	return
}
