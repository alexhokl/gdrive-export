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

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", fmt.Sprintf("config file (default is %s)", filepath.Join(getConfigDir(), appName, "config.yaml")))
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
// for commands which do not call Google APIs.
func validateToken(cmd *cobra.Command, _ []string) error {
	for c := cmd; c != nil; c = c.Parent() {
		switch c.Name() {
		case "login", "help", "completion":
			return nil
		}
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
