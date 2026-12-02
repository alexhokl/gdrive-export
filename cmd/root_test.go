package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/alexhokl/helper/cli"
	"github.com/spf13/viper"
)

// TestWriteConfigCreatesMissingFile covers the first login, when no
// configuration file exists yet and viper.WriteConfig would fail.
func TestWriteConfigCreatesMissingFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	viper.Reset()
	t.Cleanup(viper.Reset)

	cli.ConfigureViper("", appName, false, "")
	viper.Set("refresh_token", "secret")

	if err := writeConfig(); err != nil {
		t.Fatalf("writeConfig() error = %v", err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir() error = %v", err)
	}
	path := filepath.Join(configDir, appName, "config.yaml")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("configuration file not created: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("permissions = %o, want 600", perm)
	}

	// later writes (such as a token refresh) go to the same file
	viper.Set("refresh_token", "rotated")
	if err := viper.WriteConfig(); err != nil {
		t.Fatalf("WriteConfig() after first save error = %v", err)
	}

	viper.Reset()
	cli.ConfigureViper("", appName, false, "")
	if got := viper.GetString("refresh_token"); got != "rotated" {
		t.Errorf("refresh_token = %q, want %q", got, "rotated")
	}
}
