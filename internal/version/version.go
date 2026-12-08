// Package version holds build-time version information for FERMAN binaries.
//
// Values are injected at build time with -ldflags, for example:
//
//	go build -ldflags "-X github.com/aspirin052/ferman/internal/version.Version=v0.0.1" ./cmd/ferman-agent
package version

import (
	"fmt"
	"runtime"
)

// These are overridden at build time via -ldflags.
var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

// String returns a human-readable version line for the given component name.
func String(component string) string {
	return fmt.Sprintf("%s %s (commit %s, built %s, %s/%s)",
		component, Version, Commit, Date, runtime.GOOS, runtime.GOARCH)
}
