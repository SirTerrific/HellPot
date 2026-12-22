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

// As root, the log file must be created in a root owned directory that also holds other things,
// belong to PUID, and stay writable after the switch. Nothing else may change owner, and a link
// planted as the log file must not be followed. Runs in a child process: it changes the user.
func TestOpenLogAndDrop(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root")
	}
	if file := os.Getenv("HELLPOT_TEST_LOG"); file != "" {
		f, err := openLogAndDrop(file)
		if os.Geteuid() != 65532 {
			os.Exit(2)
		}
		if err != nil {
			os.Exit(3)
		}
		if _, err = f.WriteString("x\n"); err != nil {
			os.Exit(4)
		}
		os.Exit(0)
	}
	// directly under /tmp: the parents of t.TempDir() are root only, PUID could not reach the file
	dir, err := os.MkdirTemp("", "hellpot")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if err = os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(dir, ".gitkeep")
	if err = os.WriteFile(other, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dir, "HellPot_old.log")
	if err = os.WriteFile(old, []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	symlink, hardlink := filepath.Join(dir, "symlink.log"), filepath.Join(dir, "hardlink.log")
	if err = os.Symlink(other, symlink); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(dir, "secret")
	if err = os.WriteFile(secret, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err = os.Link(secret, hardlink); err != nil {
		t.Fatal(err)
	}

	fresh := filepath.Join(dir, "HellPot.log")
	for file, want := range map[string]int{fresh: 0, old: 0, symlink: 3, hardlink: 3} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestOpenLogAndDrop$")
		cmd.Env = append(os.Environ(), "HELLPOT_TEST_LOG="+file, "PUID=65532")
		out, err := cmd.CombinedOutput()
		code := 0
		if exitErr, ok := err.(*exec.ExitError); ok {
			code = exitErr.ExitCode()
		}
		if code != want {
			t.Errorf("%s: exit code %d, want %d: %s", filepath.Base(file), code, want, out)
		}
	}
	for p, want := range map[string]uint32{fresh: 65532, old: 65532, dir: 0, other: 0, secret: 0} {
		st, err := os.Lstat(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := st.Sys().(*syscall.Stat_t).Uid; got != want {
			t.Errorf("%s: owner %d, want %d", filepath.Base(p), got, want)
		}
	}
}
