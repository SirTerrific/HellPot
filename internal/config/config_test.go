package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/rs/zerolog"
)

// A trailing comma or a space in a list must not create an empty or padded item:
// an empty user agent match is found in every request, so every visitor would get a 404.
func TestListsAreCleaned(t *testing.T) {
	setDefaults()
	t.Setenv("HELLPOT_HTTP_ROUTER_PATHS", " a , b ,")
	t.Setenv("HELLPOT_HTTP_UAGENT__STRING__BLACKLIST", "curl,")
	associateExportedVariables()
	if want := []string{"a", "b"}; !reflect.DeepEqual(Paths, want) {
		t.Fatalf("Paths = %q, want %q", Paths, want)
	}
	if want := []string{"curl"}; !reflect.DeepEqual(UseragentBlacklistMatchers, want) {
		t.Fatalf("UseragentBlacklistMatchers = %q, want %q", UseragentBlacklistMatchers, want)
	}
}

// A config file that cannot be parsed must stop HellPot and stay untouched, never be replaced by the defaults.
func TestBrokenConfigIsNeverOverwritten(t *testing.T) {
	if os.Getenv("HELLPOT_TEST_INIT") == "1" {
		Init()
		os.Exit(0)
	}
	if _, err := os.Stat("/etc/HellPot/config.toml"); err == nil {
		t.Skip("/etc/HellPot/config.toml would be used first")
	}

	dir := t.TempDir()
	cfg := filepath.Join(dir, "HellPot", "config.toml")
	broken := []byte("this is = = not toml\n")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, broken, 0o600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestBrokenConfigIsNeverOverwritten$")
	cmd.Env = append(os.Environ(), "HELLPOT_TEST_INIT=1", "XDG_CONFIG_HOME="+dir, "APPDATA="+dir, "HOME="+dir)
	out, err := cmd.CombinedOutput()

	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("want exit code 1, got err=%v output=%s", err, out)
	}
	got, _ := os.ReadFile(cfg)
	if string(got) != string(broken) {
		t.Fatalf("config file was modified: %q", got)
	}
}

// A bad socket permission string must stop HellPot instead of leaving the socket with mode 0.
func TestBadSocketPermissionsExit(t *testing.T) {
	if os.Getenv("HELLPOT_TEST_PERMS") == "1" {
		setDefaults()
		associateExportedVariables()
		os.Exit(0)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestBadSocketPermissionsExit$")
	cmd.Env = append(os.Environ(), "HELLPOT_TEST_PERMS=1",
		"HELLPOT_HTTP_USE__UNIX__SOCKET=true", "HELLPOT_HTTP_UNIX__SOCKET__PERMISSIONS=0o666")
	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("want exit code 1, got err=%v output=%s", err, out)
	}
}

// The Docker deployment behind a reverse proxy relies on this variable; if the
// env key mapping breaks, the limit silently falls back to 10.
func TestMaxConnsPerIPFromEnv(t *testing.T) {
	t.Setenv("HELLPOT_PERFORMANCE_MAX__CONNS__PER__IP", "100")
	associateExportedVariables()
	if MaxConnsPerIP != 100 {
		t.Fatalf("MaxConnsPerIP = %d, want 100", MaxConnsPerIP)
	}
}

// List options given as environment variables must not come out empty:
// an empty path list serves 404 everywhere.
func TestListsFromEnv(t *testing.T) {
	setDefaults()
	t.Setenv("HELLPOT_HTTP_ROUTER_PATHS", "a,b")
	t.Setenv("HELLPOT_HTTP_UAGENT__STRING__BLACKLIST", "x,y")
	associateExportedVariables()
	if want := []string{"a", "b"}; !reflect.DeepEqual(Paths, want) {
		t.Fatalf("Paths = %q, want %q", Paths, want)
	}
	if want := []string{"x", "y"}; !reflect.DeepEqual(UseragentBlacklistMatchers, want) {
		t.Fatalf("UseragentBlacklistMatchers = %q, want %q", UseragentBlacklistMatchers, want)
	}
}

// debug = false and trace = false must hide the debug and trace lines.
func TestLogLevelFollowsConfig(t *testing.T) {
	prev := zerolog.GlobalLevel()
	t.Cleanup(func() { zerolog.SetGlobalLevel(prev) })
	for _, c := range []struct {
		debug, trace string
		want         zerolog.Level
	}{
		{"false", "false", zerolog.InfoLevel},
		{"true", "false", zerolog.DebugLevel},
		{"false", "true", zerolog.TraceLevel},
	} {
		setDefaults()
		t.Setenv("HELLPOT_LOGGER_DEBUG", c.debug)
		t.Setenv("HELLPOT_LOGGER_TRACE", c.trace)
		Debug, Trace = false, false
		associateExportedVariables()
		if got := zerolog.GlobalLevel(); got != c.want {
			t.Errorf("debug=%s trace=%s: level %s, want %s", c.debug, c.trace, got, c.want)
		}
	}
}
