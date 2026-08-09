// Package buildinfo carries build-time identity for the binary.
//
// It is a leaf package — it imports nothing — so cmd/, internal/api and
// internal/mcp can all depend on it without creating an import cycle.
package buildinfo

// ProgramName is the name this binary is installed and invoked as. It appears
// in the root command's Use, in `version` output, in the MCP server's
// Implementation.Name, and in every "Run: <name> login" hint.
//
// Override it at build time to ship the same source under a different name
// (a fork build that has to coexist with an upstream install, say):
//
//	go build -ldflags \
//	  "-X github.com/tajchert/suuntool/internal/buildinfo.ProgramName=mytool"
//
// The default reproduces the historical behavior exactly, so an unstamped
// build is indistinguishable from one made before this package existed.
//
// Keep the plain string-literal initializer: the linker's -X flag only
// rewrites package-level string vars whose initializer is a constant, so
// deriving this from another variable would silently stop the stamping.
var ProgramName = "suuntool"
