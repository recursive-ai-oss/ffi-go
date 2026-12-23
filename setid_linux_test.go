//go:build !android && (amd64 || arm64)

package ffi

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
)

// The calls that change the process's identity work on every thread at once.
// Without cgo they need the C functions this package hands to package syscall;
// with the process's own IDs they change nothing.
func TestSetIDs(t *testing.T) {
	uid, euid, gid, egid := os.Getuid(), os.Geteuid(), os.Getgid(), os.Getegid()
	groups, err := os.Getgroups()
	if err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func() error{
		"Setuid":    func() error { return syscall.Setuid(uid) },
		"Seteuid":   func() error { return syscall.Seteuid(euid) },
		"Setgid":    func() error { return syscall.Setgid(gid) },
		"Setegid":   func() error { return syscall.Setegid(egid) },
		"Setreuid":  func() error { return syscall.Setreuid(uid, euid) },
		"Setregid":  func() error { return syscall.Setregid(gid, egid) },
		"Setresuid": func() error { return syscall.Setresuid(uid, euid, -1) },
		"Setresgid": func() error { return syscall.Setresgid(gid, egid, -1) },
	} {
		if err := call(); err != nil {
			t.Errorf("%s with the process's own IDs: %v", name, err)
		}
	}
	// Setting even the same list of groups needs a privilege, so for an
	// ordinary user this also shows that errno comes back.
	if err := syscall.Setgroups(groups); euid == 0 && err != nil || euid != 0 && !errors.Is(err, syscall.EPERM) {
		t.Errorf("Setgroups: %v", err)
	}
	if euid != 0 {
		for name, err := range map[string]error{
			"Setuid(0)":        syscall.Setuid(0),
			"Setresgid(0,0,0)": syscall.Setresgid(0, 0, 0),
		} {
			if !errors.Is(err, syscall.EPERM) {
				t.Errorf("%s: %v, want EPERM", name, err)
			}
		}
	}
	// As in every cgo program.
	if _, _, errno := syscall.AllThreadsSyscall(syscall.SYS_GETPID, 0, 0, 0); errno != syscall.ENOTSUP {
		t.Errorf("AllThreadsSyscall: %v, want ENOTSUP", errno)
	}
}

// A real change of user and group reaches every thread of the process. It runs
// in a child process: as root if the tests are, else in a user namespace with a
// range of IDs.
func TestSetIDsReachEveryThread(t *testing.T) {
	if os.Getenv("FFI_TEST_SETID_CHILD") != "" {
		changeIdentity(t)
		return
	}
	args := []string{os.Args[0]}
	if os.Geteuid() != 0 {
		args = []string{"unshare", "--user", "--map-root-user", "--map-auto", os.Args[0]}
	}
	// Skip where there is no user namespace with a range of IDs, or where the
	// system cannot start this binary by itself (run under an emulator).
	if out, err := exec.Command(args[0], append(args[1:len(args):len(args)], "-test.run=^$")...).CombinedOutput(); err != nil {
		t.Skipf("cannot run a child here: %v %.200s", err, out)
	}
	args = append(args, "-test.run=^TestSetIDsReachEveryThread$", "-test.v")
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(os.Environ(), "FFI_TEST_SETID_CHILD=1")
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "threads changed") {
		t.Fatalf("child: %v\n%s", err, out)
	}
	t.Logf("%s", out)
}

func changeIdentity(t *testing.T) {
	// Hold 16 goroutines on threads of their own.
	var ready sync.WaitGroup
	done := make(chan struct{})
	defer close(done)
	for range 16 {
		ready.Add(1)
		go func() {
			runtime.LockOSThread()
			ready.Done()
			<-done
		}()
	}
	ready.Wait()
	if err := syscall.Setgroups([]int{1}); err != nil {
		t.Fatalf("Setgroups: %v", err)
	}
	if err := syscall.Setresgid(1, 1, 1); err != nil {
		t.Fatalf("Setresgid: %v", err)
	}
	if err := syscall.Setresuid(1, 1, 1); err != nil {
		t.Fatalf("Setresuid: %v", err)
	}
	tasks, err := os.ReadDir("/proc/self/task")
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) < 17 {
		t.Fatalf("only %d threads", len(tasks))
	}
	for _, task := range tasks {
		status, err := os.ReadFile("/proc/self/task/" + task.Name() + "/status")
		if err != nil {
			continue // the thread has ended
		}
		for _, line := range strings.Split(string(status), "\n") {
			key, value, _ := strings.Cut(line, ":")
			if got := strings.Join(strings.Fields(value), " "); (key == "Uid" || key == "Gid") && got != "1 1 1 1" || key == "Groups" && got != "1" {
				t.Errorf("thread %s: %s is %q", task.Name(), key, got)
			}
		}
	}
	t.Logf("%d threads changed", len(tasks))
}
