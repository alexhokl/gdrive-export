package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/alexhokl/helper/authhelper"
	"github.com/alexhokl/helper/cli"
	"github.com/alexhokl/helper/googleapi"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	drive "google.golang.org/api/drive/v3"
	sheets "google.golang.org/api/sheets/v4"
)

type loginOptions struct {
	credentialsFilePath string
	clientID            string
	clientSecret        string
}

var loginOpts loginOptions

// readOnlyScopes are the scopes of every way to authenticate.
var readOnlyScopes = []string{
	drive.DriveReadonlyScope,
	sheets.SpreadsheetsReadonlyScope,
}

// loginCmd represents the login command
var loginCmd = &cobra.Command{
	Use:     "login",
	Short:   "Log onto Google Drive and Google Sheets APIs (read-only)",
	PreRunE: validateLoginOptions,
	RunE:    runLogin,
}

func init() {
	rootCmd.AddCommand(loginCmd)

	flags := loginCmd.Flags()
	flags.StringVar(&loginOpts.credentialsFilePath, "credentials", "", "Path to credentials file (it is a JSON file downloaded from Google Cloud Console)")
	flags.StringVar(&loginOpts.clientID, "client-id", "", "OAuth Client ID")
	flags.StringVar(&loginOpts.clientSecret, "client-secret", "", "OAuth Client Secret")
}

func runLogin(_ *cobra.Command, _ []string) error {
	ctx := context.Background()
	scopes := readOnlyScopes

	savedAccessToken, err := authhelper.LoadTokenFromViper()
	if err != nil {
		return err
	}

	var client *googleapi.GoogleClient
	if loginOpts.credentialsFilePath != "" {
		client, err = googleapi.New(
			ctx,
			loginOpts.credentialsFilePath,
			savedAccessToken,
			scopes,
		)
	} else {
		clientID := loginOpts.clientID
		if clientID == "" {
			clientID = viper.GetString("client_id")
		}
		clientSecret := loginOpts.clientSecret
		if clientSecret == "" {
			clientSecret = viper.GetString("client_secret")
		}
		client, err = googleapi.NewFromClientIDSecret(
			ctx,
			clientID,
			clientSecret,
			scopes,
			savedAccessToken,
		)
	}
	if err != nil {
		return err
	}

	token, err := client.GetToken()
	if err != nil {
		return err
	}
	if err := authhelper.SaveTokenToViper(token); err != nil {
		return err
	}
	viper.Set("client_id", client.Config.ClientID)
	viper.Set("client_secret", client.Config.ClientSecret)
	viper.Set("scopes", client.Config.Scopes)
	viper.Set("redirect_uri", client.Config.RedirectURL)
	viper.Set("auth_url", client.Config.Endpoint.AuthURL)
	viper.Set("token_url", client.Config.Endpoint.TokenURL)
	if err := cli.WriteConfig(); err != nil {
		return err
	}
	fmt.Printf("Login has been completed successfully. Tokens are stored in [%s]\n", viper.ConfigFileUsed())

	return nil
}

func validateLoginOptions(_ *cobra.Command, _ []string) error {
	if loginOpts.credentialsFilePath != "" {
		if _, err := os.Stat(loginOpts.credentialsFilePath); errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("file [%s] does not exist: %w", loginOpts.credentialsFilePath, err)
		}
		return nil
	}

	if viper.GetString("client_id") == "" && loginOpts.clientID == "" {
		return errors.New("client_id is not configured previously. Please specify it with --client-id or --credentials")
	}
	if viper.GetString("client_secret") == "" && loginOpts.clientSecret == "" {
		return errors.New("client_secret is not configured previously. Please specify it with --client-secret or --credentials")
	}

	return nil
}
