package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"testing"
)

func withVersion(t *testing.T, tag, module string) {
	t.Helper()
	oldTag, oldRead := GitTag, readBuildInfo
	t.Cleanup(func() { GitTag, readBuildInfo = oldTag, oldRead })
	GitTag = tag
	readBuildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: module}}, true
	}
}

func TestVersionResolution(t *testing.T) {
	cases := []struct{ tag, module, want string }{
		{"v1.2.3", "v9.9.9", "v1.2.3"},
		{"", "v0.0.2", "v0.0.2"},
		{"", "v0.0.2-0.20261206120000-14ae15b1c2d3+dirty", "v0.0.2-0.20261206120000-14ae15b1c2d3+dirty"},
		{"", "(devel)", "dev"},
		{"", "", "dev"},
	}
	for _, c := range cases {
		withVersion(t, c.tag, c.module)
		if got := Version(); got != c.want {
			t.Errorf("Version() with tag %q, module %q = %q, want %q", c.tag, c.module, got, c.want)
		}
	}
}

// The version command must work without a config and must not create one.
func TestVersionCommandNeedsNoConfig(t *testing.T) {
	withVersion(t, "v1.2.3", "")
	cfg := filepath.Join(t.TempDir(), "ginit.yaml")
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"version", "--config", cfg})
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetArgs(nil)
		cfgFile = ""
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	want := "ginit v1.2.3 (" + runtime.Version() + ", " + runtime.GOOS + "/" + runtime.GOARCH + ")\n"
	if out.String() != want {
		t.Errorf("output = %q, want %q", out.String(), want)
	}
	if _, err := os.Stat(cfg); !os.IsNotExist(err) {
		t.Errorf("config file was created (stat err = %v)", err)
	}
}
