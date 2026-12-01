package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var errBilibiliCastChanged = errors.New("投屏内容已变化，请返回首页重试")
var bilibiliBVID = regexp.MustCompile("^BV[0-9A-Za-z]{10}$")

// Only public media identifiers enter snapshots, links and the page-list query.
type bilibiliVideo struct {
	AID     string `json:"aid,omitempty"`
	BVID    string `json:"bvid,omitempty"`
	CID     string `json:"cid,omitempty"`
	Page    string `json:"page,omitempty"`
	Episode string `json:"episode,omitempty"`
	Room    string `json:"room,omitempty"`
}

func bilibiliNumber(value string) string {
	if len(value) == 0 || len(value) > 19 || strings.Trim(value, "0123456789") != "" {
		return ""
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n <= 0 {
		return ""
	}
	return strconv.FormatInt(n, 10)
}

func bilibiliVideoFromNVA(params map[string]any) *bilibiliVideo {
	number := func(keys ...string) string {
		for _, key := range keys {
			if id := bilibiliNumber(nvaString(params[key])); id != "" {
				return id
			}
		}
		return ""
	}
	v := &bilibiliVideo{AID: number("aid", "oid"), CID: number("cid"), Page: number("p", "page"), Episode: number("epId", "epid"), Room: number("roomId", "room_id")}
	if bv := nvaString(params["bvid"]); bilibiliBVID.MatchString(bv) {
		v.BVID = bv
	}
	if v.AID == "" && v.BVID == "" && v.Episode == "" && v.Room == "" {
		return nil
	}
	return v
}

func bilibiliVideoFromURL(u *url.URL) *bilibiliVideo {
	if u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return nil
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch strings.ToLower(u.Host) {
	case "www.bilibili.com", "m.bilibili.com", "bilibili.com":
		if len(parts) == 2 && parts[0] == "video" {
			id := parts[1]
			return bilibiliVideoFromNVA(map[string]any{"bvid": id, "aid": strings.TrimPrefix(id, "av"), "p": u.Query().Get("p")})
		}
		if len(parts) == 3 && parts[0] == "bangumi" && parts[1] == "play" && strings.HasPrefix(parts[2], "ep") {
			return bilibiliVideoFromNVA(map[string]any{"epId": parts[2][2:]})
		}
	case "live.bilibili.com":
		if len(parts) == 1 {
			return bilibiliVideoFromNVA(map[string]any{"roomId": parts[0]})
		}
	case "player.bilibili.com":
		if u.Path == "/player.html" {
			q := u.Query()
			return bilibiliVideoFromNVA(map[string]any{"aid": q.Get("aid"), "bvid": q.Get("bvid"), "cid": q.Get("cid"), "page": q.Get("page"), "epId": q.Get("episodeId")})
		}
	}
	return nil
}

func (v bilibiliVideo) pageURL(position float64) string {
	if v.Room != "" {
		return "https://live.bilibili.com/" + v.Room
	}
	q := url.Values{"t": {strconv.Itoa(int(clampSeconds(position)))}}
	if v.Episode != "" {
		return "https://www.bilibili.com/bangumi/play/ep" + v.Episode + "?" + q.Encode()
	}
	if v.Page != "" {
		q.Set("p", v.Page)
	}
	return "https://www.bilibili.com/video/" + firstNonEmpty(v.BVID, "av"+v.AID) + "/?" + q.Encode()
}

func (v bilibiliVideo) playerURL(position float64) string {
	// An explicit page without a CID is selected by the canonical video page.
	if v.Room != "" || (v.Page != "" && v.CID == "" && v.Episode == "") {
		return v.pageURL(position)
	}
	q := url.Values{"danmaku": {"1"}, "t": {strconv.Itoa(int(clampSeconds(position)))}}
	if v.Episode != "" {
		q.Set("episodeId", v.Episode)
	} else {
		if v.BVID != "" {
			q.Set("bvid", v.BVID)
		} else {
			q.Set("aid", v.AID)
		}
		if v.CID != "" {
			q.Set("cid", v.CID)
		}
		if v.Page != "" {
			q.Set("page", v.Page)
		}
	}
	return "https://player.bilibili.com/player.html?" + q.Encode()
}

// The video page takes a one-based p, while NVA senders often supply only cid.
func (a *App) bilibiliPhoneURL(ctx context.Context, v bilibiliVideo, position float64) (string, error) {
	if v.Room != "" || v.Episode != "" || v.Page != "" || v.CID == "" {
		return v.pageURL(position), nil
	}
	q := url.Values{}
	if v.BVID != "" {
		q.Set("bvid", v.BVID)
	} else {
		q.Set("aid", v.AID)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bilibili.com/x/player/pagelist?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	client := a.nvaHTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err == nil {
		defer resp.Body.Close()
		var payload struct {
			Code int
			Data []struct {
				CID  json.Number
				Page int
			}
		}
		if resp.StatusCode == http.StatusOK && json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload) == nil && payload.Code == 0 {
			for _, p := range payload.Data {
				if string(p.CID) == v.CID && p.Page > 0 {
					v.Page = strconv.Itoa(p.Page)
					return v.pageURL(position), nil
				}
			}
		}
	}
	return "", errors.New("暂时无法确认分P，请在手机 B 站打开投屏前的视频")
}

type bilibiliOverlay struct {
	Text        string `json:"text"`
	RemainingMS int64  `json:"remainingMs"`
}

func (a *App) showBilibiliDanmaku(id, content string) error {
	content = strings.TrimSpace(content)
	if content == "" || utf8.RuneCountInString(content) > 120 || strings.IndexFunc(content, unicode.IsControl) >= 0 {
		return errors.New("请输入 1 至 120 个字的单行弹幕")
	}
	a.castMu.Lock()
	defer a.castMu.Unlock()
	s := &a.castSession
	if id == "" || !s.Active || s.ID != id || s.Mode != "media" || (s.Source != "哔哩必连" && s.Bilibili == nil) {
		return errBilibiliCastChanged
	}
	if s.danmakuHidden {
		return errors.New("请先打开发送端的投屏弹幕开关")
	}
	switch s.Backend {
	case "mpv":
		if a.mpv != nil && a.mpv.showDanmaku(id, content) == nil {
			return nil
		}
		return errors.New("MPV 尚未就绪，请稍后重试")
	case "", "html5":
		s.overlayText, s.overlayUntil = content, time.Now().Add(4*time.Second)
		return nil
	default:
		return errors.New("当前播放器不支持本地弹幕")
	}
}

func (a *App) switchBilibiliDanmaku(id string, open bool) {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	s := &a.castSession
	if id == "" || !s.Active || s.ID != id || s.Source != "哔哩必连" {
		return
	}
	s.danmakuHidden = !open
	if !open {
		s.overlayText = ""
		if s.Backend == "mpv" && a.mpv != nil {
			_ = a.mpv.showDanmaku(id, "")
		}
	}
}

func (a *App) handleBilibiliCast(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	var req struct{ ID, Action, Text string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req) != nil {
		writeJSON(w, 400, map[string]string{"error": "请求格式错误"})
		return
	}
	status := a.currentCastStatus()
	if !status.Active || req.ID == "" || status.ID != req.ID {
		writeJSON(w, 409, map[string]string{"error": errBilibiliCastChanged.Error()})
		return
	}
	result := map[string]string{}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var err error
	switch {
	case req.Action == "show":
		err = a.showBilibiliDanmaku(req.ID, req.Text)
	case status.Bilibili == nil:
		err = errors.New("当前投屏缺少 B 站视频标识")
	case req.Action == "phone":
		result["url"], err = a.bilibiliPhoneURL(ctx, *status.Bilibili, status.PositionSeconds)
		if now := a.currentCastStatus(); now.ID != req.ID || !now.Active {
			err = errBilibiliCastChanged
		}
	case req.Action == "player":
		target := status.Bilibili.playerURL(status.PositionSeconds)
		var started CastStatus
		started, err = a.startCast(ctx, castStartRequest{URL: target, Mode: "page", Title: status.Title, Source: "B站官方播放器", bilibili: status.Bilibili, expectedID: req.ID, StartTime: &status.PositionSeconds}, actor.Label)
		if err == nil && started.Status == "error" {
			err = errors.New("电脑未能打开 B 站播放器")
		}
	default:
		err = errors.New("未知弹幕操作")
	}
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}
