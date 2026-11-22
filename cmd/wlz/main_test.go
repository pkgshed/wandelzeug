package main

import (
	"os"
	"testing"

	"github.com/pkgshed/wandelzeug/internal/prompts"
)

// runAsWlz makes the test binary act as wlz when a test starts it with
// this variable, so the questions run in a real pseudo-terminal.
const runAsWlz = "WLZ_TEST_RUN_AS_WLZ"

func TestMain(m *testing.M) {
	if os.Getenv(runAsWlz) == "1" {
		rt := defaultRuntime()
		rt.asker = prompts.Terminal{}
		os.Exit(run(os.Args[1:], rt))
	}
	os.Exit(m.Run())
}
