package extra

import (
	"strings"
	"testing"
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
