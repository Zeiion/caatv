package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestControlTakeoverRequiresHostApproval(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	current, err := application.store.PairDevice("Living Room Phone")
	if err != nil {
		t.Fatalf("pair current: %v", err)
	}
	requester, err := application.store.PairDevice("Bedroom Phone")
	if err != nil {
		t.Fatalf("pair requester: %v", err)
	}
	if !application.acquireControl(current.Token, current.Label) {
		t.Fatal("expected current device to acquire control")
	}

	beforeApproval := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", requester.Token, map[string]any{
		"type": "key",
		"key":  "enter",
	})
	if beforeApproval.Code != http.StatusConflict {
		t.Fatalf("requester controlled before approval: status=%d body=%s", beforeApproval.Code, beforeApproval.Body.String())
	}

	request := doJSONTestRequest(t, handler, http.MethodPost, "/api/control/takeover/request", requester.Token, nil)
	if request.Code != http.StatusOK {
		t.Fatalf("takeover request status=%d body=%s", request.Code, request.Body.String())
	}
	var info ControlTakeoverInfo
	decodeCastTestJSON(t, request.Body, &info)
	if !info.Active || info.RequesterLabel != requester.Label || info.CurrentController != current.Label || info.ID == "" {
		t.Fatalf("unexpected takeover info: %+v", info)
	}

	host := doJSONTestRequest(t, handler, http.MethodGet, "/api/host", "", nil)
	if host.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", host.Code, host.Body.String())
	}
	var hostInfo hostResponse
	decodeCastTestJSON(t, host.Body, &hostInfo)
	if hostInfo.ControlTakeover == nil || hostInfo.ControlTakeover.ID != info.ID {
		t.Fatalf("host did not expose takeover request: %+v", hostInfo.ControlTakeover)
	}

	approve := doJSONTestRequest(t, handler, http.MethodPost, "/api/control/takeover/respond", "", map[string]any{
		"id":      info.ID,
		"approve": true,
	})
	if approve.Code != http.StatusOK {
		t.Fatalf("approve status=%d body=%s", approve.Code, approve.Body.String())
	}

	afterApprovalOld := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", current.Token, map[string]any{
		"type": "key",
		"key":  "enter",
	})
	if afterApprovalOld.Code != http.StatusConflict {
		t.Fatalf("old controller still controls after approval: status=%d body=%s", afterApprovalOld.Code, afterApprovalOld.Body.String())
	}
	afterApprovalNew := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", requester.Token, map[string]any{
		"type": "key",
		"key":  "enter",
	})
	if afterApprovalNew.Code != http.StatusOK {
		t.Fatalf("new controller not allowed after approval: status=%d body=%s", afterApprovalNew.Code, afterApprovalNew.Body.String())
	}
}

func doJSONTestRequest(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("X-CAATV-Token", token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
