package extra

import (
	"regexp"
	"strings"
	"testing"

	"github.com/SirTerrific/HellPot/internal/config"
)

// The banner is an embedded base64+gzip string: a broken decoder would crash or blank the start-up.
func TestBannerDecodes(t *testing.T) {
	out := process(hellpot)
	if !strings.Contains(out, "\x1b[") {
		t.Fatalf("banner has no color codes: %q", out)
	}
	if strings.Contains(out, "$") {
		t.Fatalf("banner has unreplaced placeholders: %q", out)
	}
}

// Each version number must be shown whole: 1.0.10 is not 1.0.1.
func TestBannerShowsVersion(t *testing.T) {
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	prev := config.Version
	defer func() { config.Version = prev }()
	for version, want := range map[string]string{
		"1.0.5": "1.0.5", "1.0.10": "1.0.10", "1.10.2": "1.10.2", "10.0.10": "10.0.10",
		"abc1234": "[abc1234]", "dev": "[dev]",
	} {
		config.Version = version
		if out := ansi.ReplaceAllString(process(hellpot), ""); !strings.Contains(out, want) {
			t.Errorf("version %s: banner does not show %s", version, want)
		}
	}
}
