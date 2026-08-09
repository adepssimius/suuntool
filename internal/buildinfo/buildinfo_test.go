package buildinfo

import "testing"

// The unstamped default is a compatibility contract, not an implementation
// detail: every "Run: <name> login" hint, the root command's Use, and the MCP
// server's advertised name all derive from it. A build with no -X flag has to
// stay indistinguishable from one made before this package existed.
func TestProgramName_DefaultsToSuuntool(t *testing.T) {
	if ProgramName != "suuntool" {
		t.Fatalf("unstamped default must stay %q, got %q", "suuntool", ProgramName)
	}
}
