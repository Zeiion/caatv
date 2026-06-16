package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiagnosticsEndpointReturnsReportAndDisplayProbes(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	application.logEvent("诊断测试事件")

	rec := doCastTestRequest(t, handler, http.MethodGet, "/api/diagnostics?probe=1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("diagnostics status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload DiagnosticsResponse
	decodeCastTestJSON(t, rec.Body, &payload)
	if payload.DeviceName != "CAATV Test" || payload.Report == "" {
		t.Fatalf("unexpected diagnostics payload: %+v", payload)
	}
	if !payload.Local || !payload.ProbeRequested || !payload.ProbeAllowed {
		t.Fatalf("expected local probe to be allowed: %+v", payload)
	}
	if len(payload.DisplayProbes) != 2 {
		t.Fatalf("expected noop display probes for E1/E2: %+v", payload.DisplayProbes)
	}
	if !strings.Contains(payload.Report, "CAATV Diagnostics") ||
		!strings.Contains(payload.Report, "E2 演示显示器 E2") ||
		!strings.Contains(payload.Report, "CAATV Cast 自有内容投屏") ||
		!strings.Contains(payload.Report, "桌面浏览器投屏助手") {
		t.Fatalf("report missing expected display context:\n%s", payload.Report)
	}
	if !strings.Contains(payload.ValidationChecklist, "CAATV Windows 现场验收清单") ||
		!strings.Contains(payload.ValidationChecklist, "桌面壳与服务") ||
		!strings.Contains(payload.ValidationChecklist, "Host 配置备份") ||
		!strings.Contains(payload.ValidationChecklist, "备份不包含配对 token") ||
		!strings.Contains(payload.ValidationChecklist, "显示器与 E 编号") ||
		!strings.Contains(payload.ValidationChecklist, "复制 E 屏映射") ||
		!strings.Contains(payload.ValidationChecklist, "E 屏核对条") ||
		!strings.Contains(payload.ValidationChecklist, "DLNA / DIAL / 电视发现") ||
		!strings.Contains(payload.ValidationChecklist, "CAATV Cast 自有内容投屏") {
		t.Fatalf("validation checklist missing expected sections:\n%s", payload.ValidationChecklist)
	}
	if !diagnosticCheckExists(payload.Checks, "DLNA / DIAL") ||
		!diagnosticCheckExists(payload.Checks, "DDC/CI") ||
		!diagnosticCheckExists(payload.Checks, "CAATV Cast 自有内容投屏") ||
		!diagnosticCheckExists(payload.Checks, "桌面浏览器投屏助手") {
		t.Fatalf("expected DLNA, DDC and route checks: %+v", payload.Checks)
	}
	if !strings.Contains(payload.Report, "DLNA 定向/ssdp:all/HTTP 外部") ||
		!strings.Contains(payload.ValidationChecklist, "DLNA 定向/ssdp:all/HTTP 外部") {
		t.Fatalf("diagnostics should split targeted DLNA from ssdp:all:\n%s\n%s", payload.Report, payload.ValidationChecklist)
	}
}

func TestDiagnosticsEndpointRequiresPairingForRemoteRequests(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()

	req := httptest.NewRequest(http.MethodGet, "/api/diagnostics", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("remote diagnostics without token status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestDiagnosticsEndpointRedactsLogsForRemotePairedDevice(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/diagnostics?probe=1", nil)
	req.RemoteAddr = "203.0.113.10:12345"
	req.Header.Set("X-CAATV-Token", device.Token)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("remote diagnostics status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload DiagnosticsResponse
	decodeCastTestJSON(t, rec.Body, &payload)
	if payload.Local || payload.Log.Available {
		t.Fatalf("remote diagnostics should redact local logs: %+v", payload.Log)
	}
	if !payload.ProbeAllowed {
		t.Fatalf("paired device with no active controller should be allowed to probe: %+v", payload)
	}
	if !strings.Contains(payload.Report, "Logs:") || !strings.Contains(payload.Report, "运行日志仅本机") {
		t.Fatalf("report should explain log redaction:\n%s", payload.Report)
	}
	if !strings.Contains(payload.ValidationChecklist, "发起设备：Sofa Phone") {
		t.Fatalf("validation checklist should include paired device actor:\n%s", payload.ValidationChecklist)
	}
}

func diagnosticCheckExists(checks []DiagnosticCheck, label string) bool {
	for _, check := range checks {
		if check.Label == label {
			return true
		}
	}
	return false
}
