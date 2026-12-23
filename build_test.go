//go:build !android && !ios

package ffi

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// With cgo enabled the standard library links runtime/cgo (the race detector
// and os/user's C lookup need it), which defines the runtime hooks this package
// otherwise supplies. The program must still link and run.
func TestLinksWithRuntimeCgo(t *testing.T) {
	if runtime.GOOS != "linux" || !Available {
		t.Skip("the hooks are Linux only")
	}
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("no C compiler")
	}
	out := filepath.Join(t.TempDir(), "prog")
	cmd := exec.Command("go", "build", "-o", out, "./testdata/cgolinkprog")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=1")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build with cgo: %v\n%s", err, b)
	}
	if b, err := exec.Command(out).CombinedOutput(); err != nil {
		t.Fatalf("run: %v\n%s", err, b)
	}
}

// GOOS=linux also matches Android and GOOS=darwin iOS: neither may get the
// hooks, an import of a C library, or assembly.
func TestMobileBuildsHaveNoHooks(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go tool on PATH")
	}
	for _, target := range []string{"android/arm64", "android/amd64", "android/arm", "ios/arm64", "ios/amd64"} {
		goos, goarch, _ := strings.Cut(target, "/")
		for _, cgo := range []string{"0", "1"} {
			cmd := exec.Command("go", "list", "-f", "{{.GoFiles}} {{.CgoFiles}} {{.SFiles}}", ".")
			cmd.Env = append(os.Environ(), "GOOS="+goos, "GOARCH="+goarch, "CGO_ENABLED="+cgo)
			b, err := cmd.Output()
			if err != nil {
				t.Fatalf("%s: go list: %v", target, err)
			}
			if got, want := strings.TrimSpace(string(b)), "[call.go doc.go unsupported.go] [] []"; got != want {
				t.Errorf("%s, cgo %s, builds %s, want %s", target, cgo, got, want)
			}
		}
	}
}
