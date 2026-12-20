package main

import (
	"bytes"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
)

func parseArgsForTest(args ...string) (paths []string, code int, exit bool, stdout, stderr string) {
	var out, errOut bytes.Buffer
	paths, code, exit = parseArgs(args, &out, &errOut)
	return paths, code, exit, out.String(), errOut.String()
}

func TestHelpOptionShowsUsageAndExitsSuccessfully(t *testing.T) {
	for _, opt := range []string{"-h", "--help"} {
		t.Run(opt, func(t *testing.T) {
			_, code, exit, stdout, stderr := parseArgsForTest(opt)
			if !exit || code != 0 {
				t.Errorf("exit = %v, code = %d, want true, 0", exit, code)
			}
			if stdout != usage {
				t.Errorf("stdout = %q, want usage", stdout)
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestVersionOptionShowsVersionAndExitsSuccessfully(t *testing.T) {
	_, code, exit, stdout, _ := parseArgsForTest("--version")
	if !exit || code != 0 {
		t.Errorf("exit = %v, code = %d, want true, 0", exit, code)
	}
	if !strings.HasPrefix(stdout, "normalize-filename ") || strings.Count(stdout, "\n") != 1 {
		t.Errorf("stdout = %q, want one line starting with program name", stdout)
	}
}

func TestVersionStringShowsModuleVersion(t *testing.T) {
	info := &debug.BuildInfo{Main: debug.Module{Version: "v1.1.0"}}
	if got := versionString(info, true); got != "normalize-filename v1.1.0" {
		t.Errorf("got %q", got)
	}
}

func TestVersionStringShowsDevelWithoutBuildInfo(t *testing.T) {
	for _, tc := range []struct {
		name string
		info *debug.BuildInfo
		ok   bool
	}{
		{"no build info", nil, false},
		{"empty version", &debug.BuildInfo{}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := versionString(tc.info, tc.ok); got != "normalize-filename (devel)" {
				t.Errorf("got %q", got)
			}
		})
	}
}

func TestVersionOptionFollowedByPathIsUsageError(t *testing.T) {
	_, code, exit, stdout, stderr := parseArgsForTest("--version", "foo.txt")
	if !exit || code != 2 {
		t.Errorf("exit = %v, code = %d, want true, 2", exit, code)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.HasSuffix(stderr, usage) {
		t.Errorf("stderr = %q, want usage at end", stderr)
	}
}

func TestUnknownOptionIsUsageError(t *testing.T) {
	_, code, exit, _, stderr := parseArgsForTest("-x.txt")
	if !exit || code != 2 {
		t.Errorf("exit = %v, code = %d, want true, 2", exit, code)
	}
	if !strings.HasSuffix(stderr, usage) {
		t.Errorf("stderr = %q, want usage at end", stderr)
	}
}

func TestArgumentsAfterFirstPathAreAllPaths(t *testing.T) {
	paths, _, exit, stdout, stderr := parseArgsForTest("foo.txt", "-h", "--version")
	if exit {
		t.Error("exit = true, want false")
	}
	if want := []string{"foo.txt", "-h", "--version"}; !slices.Equal(paths, want) {
		t.Errorf("paths = %q, want %q", paths, want)
	}
	if stdout != "" || stderr != "" {
		t.Errorf("stdout = %q, stderr = %q, want empty", stdout, stderr)
	}
}

func TestNoArgumentsIsPassedToRun(t *testing.T) {
	paths, _, exit, _, _ := parseArgsForTest()
	if exit || len(paths) != 0 {
		t.Errorf("exit = %v, paths = %q, want false, empty", exit, paths)
	}
}
