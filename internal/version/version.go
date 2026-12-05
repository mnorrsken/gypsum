// Package version carries the build identity, stamped with -ldflags by the
// Makefile, the Dockerfile and the release workflow.
package version

import "runtime/debug"

// Version is set at build time with -ldflags. It falls back to the module
// version recorded by the go tool, so a `go install` build still identifies
// itself.
var Version = ""

// Commit is the git revision, set at build time.
var Commit = ""

// Get returns the version, or the module version when none was stamped, or
// "dev" when that is unknown too.
func Get() string {
	if Version != "" {
		return Version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}

// String is the one-line version banner.
func String() string {
	if Commit != "" {
		return Get() + " (" + Commit + ")"
	}
	return Get()
}
