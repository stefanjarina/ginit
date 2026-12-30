package cmd

import (
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// GitTag is the version injected at build time (-ldflags -X); see Version.
var GitTag string

// readBuildInfo is a test seam for debug.ReadBuildInfo.
var readBuildInfo = debug.ReadBuildInfo

// Version is the ginit version: the GitTag injected at build time (task build,
// release builds), else the module version the Go toolchain stamped into the
// binary (`go install ...@v1.2.3`, or a VCS-derived pseudo-version for a local
// `go build` / `go install`), else "dev".
func Version() string {
	if GitTag != "" {
		return GitTag
	}
	if bi, ok := readBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}
	return "dev"
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the ginit version",
	Long: `Print the ginit version, with the Go version it was built with and the platform.
Same as ginit --version, plus build details.`,
	Args:              cobra.NoArgs,
	ValidArgsFunction: cobra.NoFileCompletions,
	// Replaces the root hook: needs no configuration.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error { return nil },
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintf(cmd.OutOrStdout(), "ginit %s (%s, %s/%s)\n", Version(), runtime.Version(), runtime.GOOS, runtime.GOARCH)
	},
}
