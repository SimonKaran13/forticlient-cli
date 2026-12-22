package main

import "testing"

func TestSubcommandFlagExitCodes(t *testing.T) {
	for _, cmd := range []string{"connections", "services", "status", "connect", "disconnect", "watch"} {
		t.Run(cmd, func(t *testing.T) {
			for _, arg := range []string{"-h", "--help"} {
				if got := run([]string{cmd, arg}); got != 0 {
					t.Errorf("%s %s: got exit code %d, want 0", cmd, arg, got)
				}
			}
			if got := run([]string{cmd, "--unknown"}); got != 2 {
				t.Errorf("%s --unknown: got exit code %d, want 2", cmd, got)
			}
		})
	}
}
