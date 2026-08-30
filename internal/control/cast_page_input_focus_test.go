package control

import (
	"math"
	"strings"
	"testing"
)

func TestClassifyCastPageProfileFailure(t *testing.T) {
	tests := []struct {
		name      string
		state     castPageInputState
		exitCode  int
		wantState castPageInputState
		required  bool
		wantError string
	}{
		{
			name:      "first ordinary input proves no page cast",
			state:     castPageInputUnknown,
			exitCode:  castPageProfileNotRunningExit,
			wantState: castPageInputInactive,
		},
		{
			name:      "active page process disappeared",
			state:     castPageInputActive,
			exitCode:  castPageProfileNotRunningExit,
			wantState: castPageInputActive,
			required:  true,
			wantError: "已退出",
		},
		{
			name:      "residual profile has no window",
			state:     castPageInputUnknown,
			exitCode:  castPageWindowMissingExit,
			wantState: castPageInputActive,
			required:  true,
			wantError: "找不到可见内容窗口",
		},
		{
			name:      "profile identity cannot be checked",
			state:     castPageInputUnknown,
			exitCode:  castPageProfileQueryExit,
			wantState: castPageInputActive,
			required:  true,
			wantError: "无法核对",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := classifyCastPageProfileFailure(test.state, test.exitCode, "query detail")
			if got.state != test.wantState {
				t.Fatalf("state=%d want=%d", got.state, test.wantState)
			}
			if got.required != test.required {
				t.Fatalf("required=%v want=%v", got.required, test.required)
			}
			if test.wantError == "" {
				if got.err != nil {
					t.Fatalf("unexpected error: %v", got.err)
				}
				return
			}
			if got.err == nil || !strings.Contains(got.err.Error(), test.wantError) {
				t.Fatalf("error=%v want substring %q", got.err, test.wantError)
			}
			if !strings.Contains(got.err.Error(), "query detail") {
				t.Fatalf("error does not preserve diagnostic detail: %v", got.err)
			}
		})
	}
}

func TestParseCastPageProfilePID(t *testing.T) {
	pid, err := parseCastPageProfilePID("PowerShell diagnostic\r\nCAATV_CAST_PAGE_PID=4242\r\n")
	if err != nil {
		t.Fatalf("parse valid pid: %v", err)
	}
	if pid != 4242 {
		t.Fatalf("pid=%d want=4242", pid)
	}

	for _, output := range []string{
		"",
		"4242",
		"CAATV_CAST_PAGE_PID=0",
		"CAATV_CAST_PAGE_PID=not-a-number",
	} {
		if _, err := parseCastPageProfilePID(output); err == nil {
			t.Fatalf("parseCastPageProfilePID(%q) unexpectedly succeeded", output)
		}
	}
}

func TestParseCastReceiverWindowIdentity(t *testing.T) {
	t.Parallel()

	identity, err := parseCastReceiverWindowIdentity("diagnostic\r\nCAATV_CAST_RECEIVER_IDENTITY=4242,998877\r\n")
	if err != nil {
		t.Fatalf("parse receiver identity: %v", err)
	}
	if identity.pid != 4242 || identity.hwnd != 998877 {
		t.Fatalf("unexpected receiver identity: %+v", identity)
	}
	for _, output := range []string{
		"",
		"CAATV_CAST_RECEIVER_IDENTITY=0,12",
		"CAATV_CAST_RECEIVER_IDENTITY=12,0",
		"CAATV_CAST_RECEIVER_IDENTITY=12",
		"CAATV_CAST_RECEIVER_IDENTITY=pid,hwnd",
	} {
		if _, err := parseCastReceiverWindowIdentity(output); err == nil {
			t.Fatalf("parseCastReceiverWindowIdentity(%q) unexpectedly succeeded", output)
		}
	}
}

func TestClampCastPagePointer(t *testing.T) {
	tests := []struct {
		name       string
		x, y       float64
		left, top  int32
		right, bot int32
		wantX      int32
		wantY      int32
		wantError  bool
	}{
		{name: "inside", x: 500, y: 300, left: 0, top: 0, right: 1920, bot: 1080, wantX: 500, wantY: 300},
		{name: "negative display", x: 100, y: -900, left: -1920, top: -1080, right: 0, bot: 0, wantX: -3, wantY: -900},
		{name: "outside all edges", x: -9000, y: 9000, left: 100, top: 200, right: 900, bot: 700, wantX: 102, wantY: 697},
		{name: "invalid", x: 0, y: 0, left: 10, top: 20, right: 10, bot: 30, wantError: true},
		{name: "non-finite", x: math.Inf(1), y: 0, left: 0, top: 0, right: 100, bot: 100, wantError: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotX, gotY, err := clampCastPagePointer(test.x, test.y, test.left, test.top, test.right, test.bot)
			if test.wantError {
				if err == nil {
					t.Fatal("expected invalid bounds error")
				}
				return
			}
			if err != nil {
				t.Fatalf("clamp: %v", err)
			}
			if gotX != test.wantX || gotY != test.wantY {
				t.Fatalf("point=(%d,%d) want=(%d,%d)", gotX, gotY, test.wantX, test.wantY)
			}
		})
	}
}
