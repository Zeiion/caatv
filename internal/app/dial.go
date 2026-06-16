package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const dialServiceType = "urn:dial-multiscreen-org:service:dial:1"

func (a *App) handleDIALDescription(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.rememberDLNAHTTPRequest(r, "DIAL description")
	baseURL := a.baseURLForRequest(r)
	w.Header().Set("Application-URL", baseURL+"/dial/apps/")
	body := fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<root xmlns="urn:schemas-upnp-org:device-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <URLBase>%s/</URLBase>
  <device>
    <deviceType>urn:dial-multiscreen-org:device:dial:1</deviceType>
    <friendlyName>%s</friendlyName>
    <manufacturer>CAATV</manufacturer>
    <modelName>CAATV DIAL Receiver</modelName>
    <modelNumber>0.1</modelNumber>
    <UDN>uuid:%s</UDN>
  </device>
</root>`, xmlText(baseURL), xmlText(a.deviceName+" DIAL"), xmlText(a.dialUUID))
	writeStringResponse(w, "text/xml; charset=utf-8", body)
}

func (a *App) handleDIALApps(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/dial/apps" && r.URL.Path != "/dial/apps/" {
		a.handleDIALApp(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.rememberDLNAHTTPRequest(r, "DIAL apps")
	writeStringResponse(w, "application/xml; charset=utf-8", `<?xml version="1.0" encoding="utf-8"?>`+
		`<serviceList xmlns="urn:dial-multiscreen-org:schemas:dial">`+
		dialAppXML("CAATV", a.currentCastStatus())+
		`</serviceList>`)
}

func (a *App) handleDIALApp(w http.ResponseWriter, r *http.Request) {
	appName := dialAppNameFromPath(r.URL.Path)
	if !isSupportedDIALApp(appName) {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		a.rememberDLNAHTTPRequest(r, "DIAL app")
		writeStringResponse(w, "application/xml; charset=utf-8", `<?xml version="1.0" encoding="utf-8"?>`+dialAppXML("CAATV", a.currentCastStatus()))
	case http.MethodPost:
		a.handleDIALLaunch(w, r)
	case http.MethodDelete:
		a.rememberDLNAHTTPRequest(r, "DIAL delete")
		status := a.stopCast("DIAL")
		writeStringResponse(w, "application/xml; charset=utf-8", `<?xml version="1.0" encoding="utf-8"?>`+dialAppXML("CAATV", status))
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleDIALLaunch(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "DIAL launch")
	launchURL, title := dialLaunchPayload(r)
	if launchURL != "" {
		status, err := a.startCast(r.Context(), castStartRequest{URL: launchURL, Title: title, Source: "DIAL"}, "DIAL")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Location", "/dial/apps/CAATV/run")
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>` + dialAppXML("CAATV", status)))
		return
	}

	a.logEvent("DIAL 应用启动：CAATV")
	w.Header().Set("Location", "/dial/apps/CAATV/run")
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="utf-8"?>` + dialAppXML("CAATV", a.currentCastStatus())))
}

func dialAppXML(name string, status CastStatus) string {
	state := "stopped"
	if status.Active {
		state = "running"
	}
	return `<service xmlns="urn:dial-multiscreen-org:schemas:dial" dialVer="2.2">` +
		`<name>` + xmlText(name) + `</name>` +
		`<options allowStop="true"/>` +
		`<state>` + state + `</state>` +
		`<link rel="run" href="run"/>` +
		`<additionalData>` +
		`<title>` + xmlText(status.Title) + `</title>` +
		`<url>` + xmlText(status.URL) + `</url>` +
		`<receiverURL>` + xmlText(status.ReceiverURL) + `</receiverURL>` +
		`</additionalData>` +
		`</service>`
}

func dialAppNameFromPath(rawPath string) string {
	trimmed := strings.Trim(strings.TrimPrefix(rawPath, "/dial/apps"), "/")
	if trimmed == "" {
		return ""
	}
	name := strings.Split(trimmed, "/")[0]
	unescaped, err := url.PathUnescape(name)
	if err != nil {
		return name
	}
	return unescaped
}

func isSupportedDIALApp(name string) bool {
	normalized := strings.ToLower(strings.TrimSpace(name))
	return normalized == "caatv" || normalized == "caatvcast" || normalized == "caatv-cast"
}

func dialLaunchPayload(r *http.Request) (string, string) {
	title := strings.TrimSpace(r.URL.Query().Get("title"))
	for _, key := range []string{"url", "cast", "uri", "v"} {
		if value := normalizeDIALLaunchURL(r.URL.Query().Get(key)); value != "" {
			return value, title
		}
	}

	body, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	bodyText := strings.TrimSpace(string(body))
	if bodyText == "" {
		return "", title
	}
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.Contains(contentType, "application/json") {
		var payload map[string]string
		if err := json.Unmarshal(body, &payload); err == nil {
			if title == "" {
				title = strings.TrimSpace(payload["title"])
			}
			for _, key := range []string{"url", "cast", "uri", "v"} {
				if value := normalizeDIALLaunchURL(payload[key]); value != "" {
					return value, title
				}
			}
		}
	}
	if strings.Contains(contentType, "application/x-www-form-urlencoded") {
		if values, err := url.ParseQuery(bodyText); err == nil {
			if title == "" {
				title = strings.TrimSpace(values.Get("title"))
			}
			for _, key := range []string{"url", "cast", "uri", "v"} {
				if value := normalizeDIALLaunchURL(values.Get(key)); value != "" {
					return value, title
				}
			}
		}
	}
	return normalizeDIALLaunchURL(bodyText), title
}

func normalizeDIALLaunchURL(value string) string {
	parsed, err := url.Parse(strings.TrimSpace(value))
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ""
	}
	return parsed.String()
}
