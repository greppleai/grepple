package cli

import (
	"strings"
	"testing"

	"github.com/greppleai/grepple/internal/cli/version"
)

func TestRunDispatchesUpdate(t *testing.T) {
	previous := version.Version
	version.Version = "test-development-build"
	t.Cleanup(func() { version.Version = previous })
	err := Run([]string{"update"})
	if err == nil || !strings.Contains(err.Error(), "self-update") {
		t.Fatalf("update returned %v; want a self-update error for an unsupported build", err)
	}
}

func TestRunUpdateHelp(t *testing.T) {
	for _, args := range [][]string{{"update", "--help"}, {"help", "update"}} {
		output := captureStdout(t, func() {
			if err := Run(args); err != nil {
				t.Fatal(err)
			}
		})
		if !strings.Contains(output, "Usage: grepple update") {
			t.Fatalf("%v output = %q", args, output)
		}
	}
}
