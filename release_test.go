package ffi

import (
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// The Go releases that RUNTIME.md was checked against.
var checkedReleases = []string{"go1.24", "go1.25", "go1.26", "go1.27"}

// The package rests on details inside the Go runtime, so a release nobody has
// compared with RUNTIME.md fails here until somebody has.
func TestReleaseIsChecked(t *testing.T) {
	version := runtime.Version() // "go1.26.8", or "go1.28rc1", or "devel ..."
	release := version
	if major, rest, ok := strings.Cut(version, "."); ok {
		digits := 0
		for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
			digits++
		}
		release = major + "." + rest[:digits]
	}
	if !slices.Contains(checkedReleases, release) {
		t.Fatalf("%s is not a checked release: compare the rows of RUNTIME.md with its source, run the tests on it, then add it here and there", version)
	}
	notes, err := os.ReadFile("RUNTIME.md")
	if err != nil {
		t.Skip("RUNTIME.md is not beside the test binary")
	}
	for _, r := range checkedReleases {
		if !strings.Contains(string(notes), r+".") {
			t.Errorf("RUNTIME.md does not name the %s release that was checked", r)
		}
	}
}
