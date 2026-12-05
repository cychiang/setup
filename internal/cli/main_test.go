package cli_test

import (
	"os"
	"testing"
)

// TestMain keeps tests off the network: a command that falls back to the
// default catalog (github:cychiang/setup) fails fast on a missing directory
// instead of depending on the live GitHub API and its rate limit. It also
// clears COLUMNS so table output does not depend on the caller's shell.
func TestMain(m *testing.M) {
	os.Unsetenv("COLUMNS")
	os.Setenv("SETUP_CATALOG", "/nonexistent/setup-test-catalog")
	os.Exit(m.Run())
}
