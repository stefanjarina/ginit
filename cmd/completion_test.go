package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// Completion must work without a config, must not create one, and must work
// when the config is broken.
func TestCompletionNeedsNoConfig(t *testing.T) {
	commands := map[string][]string{
		"bash":            {"completion", "bash"},
		"zsh":             {"completion", "zsh"},
		"fish":            {"completion", "fish"},
		"powershell":      {"completion", "powershell"},
		"complete":        {"__complete", "init", ""},
		"complete nodesc": {"__completeNoDesc", "init", ""},
	}
	for name, args := range commands {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			missing := filepath.Join(dir, "missing.yaml")
			if err := runRoot(t, missing, args); err != nil {
				t.Errorf("missing config: %v", err)
			}
			if _, err := os.Stat(missing); !os.IsNotExist(err) {
				t.Errorf("config file was created (stat err = %v)", err)
			}

			broken := filepath.Join(dir, "broken.yaml")
			if err := os.WriteFile(broken, []byte("defaultbranch: main\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := runRoot(t, broken, args); err != nil {
				t.Errorf("broken config: %v", err)
			}
		})
	}
}

// Other commands still load the config, so a broken one is reported.
func TestOtherCommandsLoadConfig(t *testing.T) {
	broken := filepath.Join(t.TempDir(), "broken.yaml")
	if err := os.WriteFile(broken, []byte("defaultbranch: main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runRoot(t, broken, []string{"config", "all"}); err == nil {
		t.Error("config all with a broken config succeeded")
	}
}

// devNull is opened once and never closed: cobra's completion command keeps
// the stdout of the first Execute.
var devNullFile *os.File

func devNull(t *testing.T) *os.File {
	t.Helper()
	if devNullFile == nil {
		f, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		devNullFile = f
	}
	return devNullFile
}

// runRoot runs the root command with cfg as the config file and discards its
// output. The config is set directly because __complete does not parse flags.
func runRoot(t *testing.T, cfg string, args []string) error {
	t.Helper()
	null := devNull(t)
	stdout, stderr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = null, null
	cfgFile = cfg
	rootCmd.SetArgs(args)
	defer func() {
		os.Stdout, os.Stderr = stdout, stderr
		cfgFile = ""
		rootCmd.SetArgs(nil)
	}()
	return rootCmd.Execute()
}
