//go:build windows

package control

import "testing"

func TestParseDisplayLevelAction(t *testing.T) {
	t.Parallel()

	level, target, ok := parseDisplayLevelAction("75_display-2")
	if !ok || level != 75 || target != "display-2" {
		t.Fatalf("unexpected level action parse: level=%d target=%q ok=%t", level, target, ok)
	}
	if _, _, ok := parseDisplayLevelAction("bad_display-2"); ok {
		t.Fatal("invalid level action parsed successfully")
	}
}

func TestParseDisplayInputActionAndSourceValues(t *testing.T) {
	t.Parallel()

	source, target, ok := parseDisplayInputAction("hdmi1_display-1")
	if !ok || source != "hdmi1" || target != "display-1" {
		t.Fatalf("unexpected input action parse: source=%q target=%q ok=%t", source, target, ok)
	}

	cases := map[string]uint32{
		"HDMI 1": 0x11,
		"hdmi2":  0x12,
		"DP1":    0x0F,
		"dp-2":   0x10,
		"0x11":   0x11,
		"17":     17,
	}
	for source, want := range cases {
		got, ok := displayInputSourceValue(source)
		if !ok || got != want {
			t.Fatalf("source %q resolved to 0x%X ok=%t, want 0x%X", source, got, ok, want)
		}
	}
}

func TestParseDisplayVCPAction(t *testing.T) {
	t.Parallel()

	code, value, target, ok := parseDisplayVCPAction("0x60_0x11_display-1")
	if !ok || code != 0x60 || value != 0x11 || target != "display-1" {
		t.Fatalf("unexpected VCP action parse: code=0x%X value=0x%X target=%q ok=%t", code, value, target, ok)
	}

	code, value, target, ok = parseDisplayVCPAction("D6_4_display-2")
	if !ok || code != 0xD6 || value != 4 || target != "display-2" {
		t.Fatalf("unexpected hex VCP parse: code=0x%X value=0x%X target=%q ok=%t", code, value, target, ok)
	}
}
