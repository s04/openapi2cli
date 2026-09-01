package cmd

import "runtime/debug"

// version is set at build time via -ldflags "-X github.com/s04/openapi2cli/cmd.version=v1.2.3".
// When unset (e.g. `go install`), it falls back to the module version from build info.
var version = ""

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
