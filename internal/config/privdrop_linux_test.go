package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

func TestWantedIDs(t *testing.T) {
	for _, c := range []struct {
		puid, pgid string
		uid, gid   int
		ok         bool
	}{
		{"", "", 0, 0, false},
		{"0", "", 0, 0, false},
		{"abc", "", 0, 0, false},
		{"65532", "", 65532, 65532, true},
		{"1000", "100", 1000, 100, true},
		{"1000", "x", 0, 0, false},
	} {
		t.Setenv("PUID", c.puid)
		t.Setenv("PGID", c.pgid)
		uid, gid, ok := wantedIDs()
		if uid != c.uid || gid != c.gid || ok != c.ok {
			t.Errorf("PUID=%q PGID=%q: got %d %d %v", c.puid, c.pgid, uid, gid, ok)
		}
	}
}

// As root, a root owned log directory and an old root owned log file must end up owned by PUID,
// and the process must run as PUID. Runs in a child process because it changes the process user.
func TestDropPrivilegesAsRoot(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	dir := os.Getenv("HELLPOT_TEST_DROP_DIR")
	if dir != "" {
		dropPrivileges(dir)
		f, err := os.OpenFile(filepath.Join(dir, "HellPot.log"), os.O_WRONLY|os.O_APPEND, 0)
		if err != nil || os.Geteuid() != 65532 {
			os.Exit(1)
		}
		_ = f.Close()
		os.Exit(0)
	}
	// directly under /tmp: the parents of t.TempDir() are root only, PUID could not reach the file
	dir, err := os.MkdirTemp("", "hellpot")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "HellPot.log"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestDropPrivilegesAsRoot$")
	cmd.Env = append(os.Environ(), "HELLPOT_TEST_DROP_DIR="+dir, "PUID=65532")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("child failed: %v %s", err, out)
	}
	st, _ := os.Stat(filepath.Join(dir, "HellPot.log"))
	if st.Sys().(*syscall.Stat_t).Uid != 65532 {
		t.Fatal("log file not given to PUID")
	}
}

// A shared folder mounted on /logs (e.g. /var/log) must keep its owner, and so must the files that
// are not HellPot logs.
func TestGiveLogDirLeavesForeignFiles(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	uidOf := func(p string) uint32 {
		st, err := os.Lstat(p)
		if err != nil {
			t.Fatal(err)
		}
		return st.Sys().(*syscall.Stat_t).Uid
	}
	dir := t.TempDir()
	logFile, other, sub := filepath.Join(dir, "HellPot.log"), filepath.Join(dir, "syslog"), filepath.Join(dir, "nginx")
	for _, p := range []string{logFile, other} {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	giveLogDir(dir, 65532, 65532)
	if uidOf(logFile) != 65532 {
		t.Error("HellPot.log not given to PUID")
	}
	for _, p := range []string{dir, other, sub} {
		if uidOf(p) != 0 {
			t.Error("owner changed: " + p)
		}
	}
}
