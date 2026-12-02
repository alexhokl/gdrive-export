package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alexhokl/gdrive-export/helper"
	"github.com/alexhokl/helper/authhelper"
	"github.com/alexhokl/helper/cli"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const appName = "gdrive-export"

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:               appName,
	Short:             "Export Google Docs as markdown and Google Sheets as CSV",
	SilenceUsage:      true,
	PersistentPreRunE: validateToken,
}

// Execute adds all child commands to the root command and sets flags
// appropriately. This is called by main.main(). It only needs to happen once
// to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	flags := rootCmd.PersistentFlags()
	flags.StringVar(&cfgFile, "config", "", fmt.Sprintf("config file (default is %s)", filepath.Join(getConfigDir(), appName, "config.yaml")))
	flags.String("service-account-key", "", "Path to the JSON key of a service account to use in place of the login token")
	flags.Bool("application-default-credentials", false, "Use Application Default Credentials in place of the login token")
	flags.String("subject", "", "Google Workspace user to impersonate via domain-wide delegation (service account only)")
	for key, flag := range map[string]string{
		helper.ServiceAccountKeyKey:             "service-account-key",
		helper.ApplicationDefaultCredentialsKey: "application-default-credentials",
		helper.SubjectKey:                       "subject",
	} {
		_ = viper.BindPFlag(key, flags.Lookup(flag))
	}
}

func initConfig() {
	cli.ConfigureViper(cfgFile, appName, false, "")
}

func getConfigDir() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	return configDir
}

// validateToken refreshes the saved token if it has expired. It is skipped
// for commands which do not call Google APIs, and when a service account is
// used.
func validateToken(cmd *cobra.Command, _ []string) error {
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "login", "help", "completion":
			return nil
		}
	}

	auth, err := helper.GetAuthSettings()
	if err != nil {
		return err
	}
	if auth.Method != helper.AuthUser {
		return nil
	}

	savedToken, config, err := helper.GetConfiguration()
	if err != nil {
		return err
	}

	if !savedToken.Valid() {
		newToken, err := authhelper.RefreshToken(context.Background(), config, savedToken)
		if err != nil {
			return fmt.Errorf("invalid token. please login again: %w", err)
		}
		if err := authhelper.SaveTokenToViper(newToken); err != nil {
			return fmt.Errorf("unable to save refreshed token: %w", err)
		}
	}

	return nil
}
