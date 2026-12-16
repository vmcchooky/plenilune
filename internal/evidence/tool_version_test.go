package evidence

import "testing"

// TestSupportedToolVersionSet pins the accepted tool-version set from
// both sides: the 1.0.x release line (1.0.1, 1.0.0) and the pre-release
// development line (0.2.0-dev) are accepted so sealed artifacts keep
// replaying across patch releases, and anything else is rejected.
func TestSupportedToolVersionSet(t *testing.T) {
	for _, v := range []string{ToolVersion, "1.0.0", LegacyToolVersion} {
		if !SupportedToolVersion(v) {
			t.Errorf("SupportedToolVersion(%q) = false, want true", v)
		}
	}
	for _, v := range []string{"", "0.1.0", "0.2.0", "1.0.2", "1.1.0", "2.0.0", "9.9.9", "1.0.0-dev", "1.0.1-dev", "v1.0.0", "v1.0.1"} {
		if SupportedToolVersion(v) {
			t.Errorf("SupportedToolVersion(%q) = true, want false", v)
		}
	}
	if ToolVersion != "1.0.1" || LegacyToolVersion != "0.2.0-dev" {
		t.Errorf("version constants drifted: ToolVersion=%q LegacyToolVersion=%q", ToolVersion, LegacyToolVersion)
	}
}
