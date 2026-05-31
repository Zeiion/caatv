package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	maxCastProbeBytes      = 128 << 10
	maxCastProbeCandidates = 12
)

type castProbeRequest struct {
	URL string `json:"url"`
}

type CastProbeResponse struct {
	URL         string                  `json:"url"`
	SourceURL   string                  `json:"sourceUrl,omitempty"`
	Title       string                  `json:"title,omitempty"`
	Mode        string                  `json:"mode"`
	ContentType string                  `json:"contentType,omitempty"`
	Castable    bool                    `json:"castable"`
	Reason      string                  `json:"reason,omitempty"`
	Candidates  []BrowserMediaCandidate `json:"candidates,omitempty"`
}

func (a *App) handleCastProbe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.authorizeCastWrite(w, r); !ok {
		return
	}

	var req castProbeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	result, err := probeCastURL(ctx, req.URL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func probeCastURL(ctx context.Context, raw string) (CastProbeResponse, error) {
	normalized, parsed, err := normalizeCastURL(raw)
	if err != nil {
		return CastProbeResponse{}, err
	}
	result := CastProbeResponse{
		URL:       normalized,
		SourceURL: normalized,
		Title:     castTitleFromURL(parsed),
		Mode:      inferCastMode(parsed),
		Castable:  true,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, normalized, nil)
	if err != nil {
		return CastProbeResponse{}, errors.New("投屏链接无法解析")
	}
	req.Header.Set("User-Agent", "CAATV Cast Probe")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,video/*,audio/*,application/vnd.apple.mpegurl,*/*;q=0.8")
	req.Header.Set("Range", fmt.Sprintf("bytes=0-%d", maxCastProbeBytes-1))

	resp, err := newCastProbeHTTPClient().Do(req)
	if err != nil {
		result.Reason = "无法读取链接，仍可按原链接投屏"
		return result, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		result.Reason = fmt.Sprintf("链接返回 HTTP %d，仍可按原链接投屏", resp.StatusCode)
		return result, nil
	}
	if resp.Request != nil && resp.Request.URL != nil {
		result.URL = resp.Request.URL.String()
		if result.SourceURL == "" {
			result.SourceURL = normalized
		}
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxCastProbeBytes))
	contentType := normalizeContentType(resp.Header.Get("Content-Type"))
	if contentType == "" && len(body) > 0 {
		contentType = normalizeContentType(http.DetectContentType(body))
	}
	result.ContentType = contentType

	if dispositionTitle := titleFromContentDisposition(resp.Header.Get("Content-Disposition")); dispositionTitle != "" {
		result.Title = dispositionTitle
	}
	if isCastProbeMediaContentType(contentType) || inferCastModeFromURL(result.URL) == "media" {
		result.Mode = "media"
		result.Reason = "识别为媒体链接"
		result.Candidates = []BrowserMediaCandidate{{
			URL:         result.URL,
			Title:       result.Title,
			Type:        "direct",
			ContentType: contentType,
			Mode:        "media",
		}}
		return result, nil
	}

	if isHTMLContentType(contentType, body) {
		meta := parseCastHTMLMetadata(string(body), result.URL)
		if meta.Title != "" {
			result.Title = meta.Title
		}
		result.Candidates = meta.Candidates
		if first, ok := firstCastProbeMediaCandidate(meta.Candidates); ok {
			result.URL = first.URL
			result.Mode = first.Mode
			if result.Mode == "" {
				result.Mode = "media"
			}
			result.ContentType = first.ContentType
			result.Reason = "从页面发现媒体候选"
			return result, nil
		}
		if len(meta.Candidates) > 0 {
			result.Mode = "page"
			result.Reason = "从页面发现网页候选"
			return result, nil
		}
		result.Mode = "page"
		result.Reason = "识别为网页链接"
		return result, nil
	}

	if result.Mode == "" {
		result.Mode = "page"
	}
	result.Reason = "按链接后缀判断"
	return result, nil
}

type castHTMLMetadata struct {
	Title      string
	Candidates []BrowserMediaCandidate
}

func parseCastHTMLMetadata(markup string, base string) castHTMLMetadata {
	meta := castHTMLMetadata{}
	if title := htmlTitle(markup); title != "" {
		meta.Title = title
	}
	seen := map[string]bool{}
	addCandidate := func(rawURL, title, candidateType, contentType string) {
		if len(meta.Candidates) >= maxCastProbeCandidates {
			return
		}
		resolved := resolveCastProbeURL(base, rawURL)
		if resolved == "" || seen[resolved] {
			return
		}
		seen[resolved] = true
		normalizedType := normalizeContentType(contentType)
		mode := inferCastModeFromURL(resolved)
		if (mode == "" || mode == "page") && (isCastProbeMediaContentType(normalizedType) || isMediaElementCandidate(candidateType)) {
			mode = "media"
		}
		meta.Candidates = append(meta.Candidates, BrowserMediaCandidate{
			URL:         resolved,
			Title:       trimBrowserSourceText(firstNonEmpty(title, meta.Title, castTitleFromRawURL(resolved)), 120),
			Type:        trimBrowserSourceText(candidateType, 24),
			ContentType: normalizedType,
			Mode:        firstNonEmpty(mode, "media"),
		})
	}

	for _, tag := range metaTags(markup) {
		attrs := htmlTagAttrs(tag)
		key := strings.ToLower(firstNonEmpty(attrs["property"], attrs["name"], attrs["itemprop"]))
		content := strings.TrimSpace(attrs["content"])
		if content == "" {
			continue
		}
		switch key {
		case "og:title":
			meta.Title = normalizeHTMLText(content)
		case "twitter:title":
			if meta.Title == "" {
				meta.Title = normalizeHTMLText(content)
			}
		case "og:video", "og:video:url", "og:video:secure_url", "twitter:player:stream", "video", "video:src", "contenturl", "embedurl":
			addCandidate(content, meta.Title, "meta", attrs["type"])
		}
	}

	for _, tag := range linkTags(markup) {
		attrs := htmlTagAttrs(tag)
		rel := strings.ToLower(attrs["rel"])
		as := strings.ToLower(attrs["as"])
		contentType := attrs["type"]
		mediaHint := as == "video" || as == "audio" || isCastProbeMediaContentType(normalizeContentType(contentType)) || mediaURLPattern.MatchString(attrs["href"])
		if mediaHint || strings.Contains(rel, "preload") {
			addCandidate(attrs["href"], meta.Title, firstNonEmpty(rel, "link"), contentType)
		}
	}
	for _, tag := range mediaElementTags(markup) {
		attrs := htmlTagAttrs(tag)
		tagName := htmlTagName(tag)
		addCandidate(attrs["src"], firstNonEmpty(attrs["title"], attrs["aria-label"], meta.Title), tagName, attrs["type"])
	}
	for _, tag := range anchorTags(markup) {
		attrs := htmlTagAttrs(tag)
		if mediaURLPattern.MatchString(attrs["href"]) {
			addCandidate(attrs["href"], meta.Title, "link", attrs["type"])
		}
	}
	for _, candidate := range jsonLDCastCandidates(markup, base, meta.Title) {
		addCandidate(candidate.URL, candidate.Title, candidate.Type, candidate.ContentType)
	}
	for _, rawURL := range scriptMediaURLs(markup) {
		addCandidate(rawURL, meta.Title, "script", "")
	}
	for _, candidate := range sitePageCandidates(markup, base, meta.Title) {
		addCandidate(candidate.URL, candidate.Title, candidate.Type, candidate.ContentType)
	}
	return meta
}

func firstCastProbeMediaCandidate(candidates []BrowserMediaCandidate) (BrowserMediaCandidate, bool) {
	for _, candidate := range candidates {
		if strings.EqualFold(candidate.Mode, "media") || isCastProbeMediaContentType(candidate.ContentType) {
			return candidate, true
		}
	}
	return BrowserMediaCandidate{}, false
}

func castTitleFromRawURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return ""
	}
	return castTitleFromURL(parsed)
}

func normalizeContentType(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	mediaType, _, err := mime.ParseMediaType(value)
	if err == nil {
		return strings.ToLower(mediaType)
	}
	if index := strings.Index(value, ";"); index >= 0 {
		value = value[:index]
	}
	return strings.ToLower(strings.TrimSpace(value))
}

func isCastProbeMediaContentType(contentType string) bool {
	if strings.HasPrefix(contentType, "video/") || strings.HasPrefix(contentType, "audio/") {
		return true
	}
	switch contentType {
	case "application/vnd.apple.mpegurl", "application/x-mpegurl", "application/dash+xml", "application/ogg":
		return true
	default:
		return false
	}
}

func isMediaElementCandidate(candidateType string) bool {
	switch strings.ToLower(strings.TrimSpace(candidateType)) {
	case "video", "audio", "source", "direct":
		return true
	default:
		return false
	}
}

func isHTMLContentType(contentType string, body []byte) bool {
	if contentType == "text/html" || contentType == "application/xhtml+xml" {
		return true
	}
	snippet := strings.TrimSpace(strings.ToLower(string(body[:min(len(body), 256)])))
	return strings.HasPrefix(snippet, "<!doctype html") || strings.HasPrefix(snippet, "<html")
}

func titleFromContentDisposition(value string) string {
	if value == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(value)
	if err != nil {
		return ""
	}
	return normalizeHTMLText(firstNonEmpty(params["filename*"], params["filename"]))
}

func htmlTitle(markup string) string {
	matches := htmlTitlePattern.FindStringSubmatch(markup)
	if len(matches) < 2 {
		return ""
	}
	return normalizeHTMLText(matches[1])
}

func metaTags(markup string) []string {
	return metaTagPattern.FindAllString(markup, 64)
}

func linkTags(markup string) []string {
	return linkTagPattern.FindAllString(markup, 64)
}

func mediaElementTags(markup string) []string {
	return mediaElementTagPattern.FindAllString(markup, 96)
}

func anchorTags(markup string) []string {
	return anchorTagPattern.FindAllString(markup, 96)
}

func anchorElements(markup string) []string {
	return anchorElementPattern.FindAllString(markup, 96)
}

func htmlTagName(tag string) string {
	tag = strings.TrimLeft(strings.TrimSpace(tag), "<")
	if tag == "" {
		return ""
	}
	fields := strings.Fields(tag)
	if len(fields) == 0 {
		return ""
	}
	return strings.ToLower(strings.Trim(fields[0], "/>"))
}

func htmlTagAttrs(tag string) map[string]string {
	attrs := map[string]string{}
	for _, match := range htmlAttrPattern.FindAllStringSubmatch(tag, -1) {
		if len(match) < 5 {
			continue
		}
		key := strings.ToLower(match[1])
		value := firstNonEmpty(match[2], match[3], match[4])
		attrs[key] = normalizeHTMLText(value)
	}
	return attrs
}

func normalizeHTMLText(value string) string {
	value = html.UnescapeString(strings.TrimSpace(value))
	return strings.Join(strings.Fields(value), " ")
}

func resolveCastProbeURL(base string, raw string) string {
	raw = strings.TrimSpace(html.UnescapeString(raw))
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if parsed.Scheme == "http" || parsed.Scheme == "https" {
		return parsed.String()
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return baseURL.ResolveReference(parsed).String()
}

func scriptMediaURLs(markup string) []string {
	urls := []string{}
	seen := map[string]bool{}
	for _, match := range scriptURLPattern.FindAllString(markup, 128) {
		normalized := normalizeScriptMediaURL(match)
		if normalized == "" || seen[normalized] || !mediaURLPattern.MatchString(normalized) {
			continue
		}
		seen[normalized] = true
		urls = append(urls, normalized)
		if len(urls) >= maxCastProbeCandidates {
			return urls
		}
	}
	return urls
}

func normalizeScriptMediaURL(raw string) string {
	value := html.UnescapeString(strings.TrimSpace(raw))
	if value == "" {
		return ""
	}
	replacements := []struct {
		old string
		new string
	}{
		{`\/`, `/`},
		{`\u0026`, `&`},
		{`\u002F`, `/`},
		{`\u003D`, `=`},
		{`\u003F`, `?`},
		{`\u003A`, `:`},
	}
	for _, replacement := range replacements {
		value = strings.ReplaceAll(value, replacement.old, replacement.new)
		value = strings.ReplaceAll(value, strings.ToLower(replacement.old), replacement.new)
	}
	return strings.Trim(value, `"'\\`)
}

func jsonLDCastCandidates(markup string, base string, fallbackTitle string) []BrowserMediaCandidate {
	candidates := []BrowserMediaCandidate{}
	for _, match := range jsonLDScriptPattern.FindAllStringSubmatch(markup, 16) {
		if len(match) < 2 {
			continue
		}
		var payload any
		if err := json.Unmarshal([]byte(html.UnescapeString(match[1])), &payload); err != nil {
			continue
		}
		visitJSONLDCast(payload, base, fallbackTitle, &candidates, 0)
		if len(candidates) >= maxCastProbeCandidates {
			return candidates[:maxCastProbeCandidates]
		}
	}
	return candidates
}

func visitJSONLDCast(value any, base string, inheritedTitle string, candidates *[]BrowserMediaCandidate, depth int) {
	if value == nil || depth > 8 || len(*candidates) >= maxCastProbeCandidates {
		return
	}
	switch typed := value.(type) {
	case []any:
		for _, item := range typed {
			visitJSONLDCast(item, base, inheritedTitle, candidates, depth+1)
		}
	case map[string]any:
		title := firstNonEmpty(jsonLDString(typed["name"]), jsonLDString(typed["headline"]), inheritedTitle)
		typeText := strings.ToLower(strings.Join(jsonLDStrings(typed["@type"]), " "))
		if strings.Contains(typeText, "videoobject") || strings.Contains(typeText, "audioobject") || strings.Contains(typeText, "mediaobject") {
			addJSONLDCastCandidate(typed["contentUrl"], base, title, candidates)
			addJSONLDCastCandidate(typed["embedUrl"], base, title, candidates)
			addJSONLDCastCandidate(typed["url"], base, title, candidates)
		}
		for _, key := range []string{"@graph", "associatedMedia", "encoding", "hasPart", "mainEntity"} {
			visitJSONLDCast(typed[key], base, title, candidates, depth+1)
		}
	}
}

func addJSONLDCastCandidate(value any, base string, title string, candidates *[]BrowserMediaCandidate) {
	if value == nil || len(*candidates) >= maxCastProbeCandidates {
		return
	}
	switch typed := value.(type) {
	case string:
		resolved := resolveCastProbeURL(base, typed)
		if resolved == "" {
			return
		}
		*candidates = append(*candidates, BrowserMediaCandidate{
			URL:   resolved,
			Title: trimBrowserSourceText(title, 120),
			Type:  "json-ld",
			Mode:  firstNonEmpty(inferCastModeFromURL(resolved), "media"),
		})
	case []any:
		for _, item := range typed {
			addJSONLDCastCandidate(item, base, title, candidates)
		}
	case map[string]any:
		addJSONLDCastCandidate(firstNonNil(typed["url"], typed["contentUrl"], typed["embedUrl"]), base, title, candidates)
	}
}

func jsonLDString(value any) string {
	text, ok := value.(string)
	if !ok {
		return ""
	}
	return normalizeHTMLText(text)
}

func jsonLDStrings(value any) []string {
	switch typed := value.(type) {
	case string:
		return []string{typed}
	case []any:
		values := []string{}
		for _, item := range typed {
			if text, ok := item.(string); ok {
				values = append(values, text)
			}
		}
		return values
	default:
		return nil
	}
}

type bilibiliPageInfo struct {
	Page int    `json:"page"`
	Part string `json:"part"`
}

func sitePageCandidates(markup string, base string, fallbackTitle string) []BrowserMediaCandidate {
	parsed, err := url.Parse(base)
	if err != nil || parsed.Host == "" {
		return nil
	}
	if isBilibiliVideoPage(parsed) {
		return bilibiliPageCandidates(markup, parsed, fallbackTitle)
	}
	if isYouTubePage(parsed) {
		return youtubePlaylistCandidates(markup, parsed)
	}
	if isGenericVideoSitePage(parsed) {
		return genericEpisodePageCandidates(markup, parsed)
	}
	return nil
}

func isBilibiliVideoPage(parsed *url.URL) bool {
	host := strings.ToLower(parsed.Hostname())
	if !strings.HasSuffix(host, "bilibili.com") {
		return false
	}
	pathValue := strings.ToLower(parsed.EscapedPath())
	return strings.Contains(pathValue, "/video/")
}

func bilibiliPageCandidates(markup string, base *url.URL, fallbackTitle string) []BrowserMediaCandidate {
	pages := parseBilibiliPages(markup)
	if len(pages) <= 1 {
		return nil
	}
	candidates := make([]BrowserMediaCandidate, 0, min(len(pages), maxCastProbeCandidates))
	seen := map[int]bool{}
	for _, page := range pages {
		if page.Page <= 0 || seen[page.Page] {
			continue
		}
		seen[page.Page] = true
		candidates = append(candidates, BrowserMediaCandidate{
			URL:   bilibiliPageURL(base, page.Page),
			Title: bilibiliPageTitle(fallbackTitle, page),
			Type:  "Bilibili 分 P",
			Mode:  "page",
		})
		if len(candidates) >= maxCastProbeCandidates {
			break
		}
	}
	return candidates
}

func parseBilibiliPages(markup string) []bilibiliPageInfo {
	for _, key := range []string{`"pages"`, `"ugc_season"`, `"sections"`} {
		start := 0
		for {
			index := strings.Index(markup[start:], key)
			if index < 0 {
				break
			}
			array := jsonArrayAfter(markup, start+index+len(key))
			start += index + len(key)
			if array == "" {
				continue
			}
			pages := decodeBilibiliPages(array)
			if len(pages) > 0 {
				return pages
			}
		}
	}
	return nil
}

func decodeBilibiliPages(array string) []bilibiliPageInfo {
	var pages []bilibiliPageInfo
	if err := json.Unmarshal([]byte(array), &pages); err == nil && len(pages) > 0 {
		return pages
	}
	var sections []struct {
		Episodes []bilibiliPageInfo `json:"episodes"`
	}
	if err := json.Unmarshal([]byte(array), &sections); err != nil {
		return nil
	}
	for _, section := range sections {
		pages = append(pages, section.Episodes...)
	}
	return pages
}

func jsonArrayAfter(markup string, index int) string {
	return jsonCollectionAfter(markup, index, '[', ']')
}

func jsonObjectAfter(markup string, index int) string {
	return jsonCollectionAfter(markup, index, '{', '}')
}

func jsonCollectionAfter(markup string, index int, open byte, close byte) string {
	colon := strings.Index(markup[index:], ":")
	if colon < 0 {
		return ""
	}
	start := index + colon + 1
	for start < len(markup) && (markup[start] == ' ' || markup[start] == '\n' || markup[start] == '\t' || markup[start] == '\r') {
		start++
	}
	if start >= len(markup) || markup[start] != open {
		return ""
	}
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(markup); i++ {
		ch := markup[i]
		if inString {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inString = false
			}
			continue
		}
		switch ch {
		case '"':
			inString = true
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return markup[start : i+1]
			}
		}
	}
	return ""
}

type youtubePlaylistItem struct {
	VideoID string
	Title   string
	Index   int
}

func isYouTubePage(parsed *url.URL) bool {
	host := strings.ToLower(parsed.Hostname())
	if host == "youtu.be" {
		return true
	}
	return host == "youtube.com" || strings.HasSuffix(host, ".youtube.com")
}

func youtubePlaylistCandidates(markup string, base *url.URL) []BrowserMediaCandidate {
	items := parseYouTubePlaylistItems(markup)
	if len(items) <= 1 {
		return nil
	}
	candidates := make([]BrowserMediaCandidate, 0, min(len(items), maxCastProbeCandidates))
	seen := map[string]bool{}
	for _, item := range items {
		if item.VideoID == "" || seen[item.VideoID] {
			continue
		}
		seen[item.VideoID] = true
		candidates = append(candidates, BrowserMediaCandidate{
			URL:   youtubeWatchURL(base, item.VideoID, item.Index),
			Title: youtubePlaylistTitle(item),
			Type:  "YouTube 播放列表",
			Mode:  "page",
		})
		if len(candidates) >= maxCastProbeCandidates {
			break
		}
	}
	return candidates
}

func parseYouTubePlaylistItems(markup string) []youtubePlaylistItem {
	items := []youtubePlaylistItem{}
	seen := map[string]bool{}
	for _, key := range []string{`"playlistPanelVideoRenderer"`, `"playlistVideoRenderer"`} {
		start := 0
		for {
			index := strings.Index(markup[start:], key)
			if index < 0 {
				break
			}
			absolute := start + index + len(key)
			start = absolute
			object := jsonObjectAfter(markup, absolute)
			if object == "" {
				continue
			}
			var renderer map[string]any
			if err := json.Unmarshal([]byte(object), &renderer); err != nil {
				continue
			}
			item := youtubePlaylistItemFromRenderer(renderer)
			if item.VideoID == "" || seen[item.VideoID] {
				continue
			}
			seen[item.VideoID] = true
			items = append(items, item)
			if len(items) >= maxCastProbeCandidates {
				return items
			}
		}
	}
	return items
}

func youtubePlaylistItemFromRenderer(renderer map[string]any) youtubePlaylistItem {
	videoID := jsonLDString(renderer["videoId"])
	if videoID == "" {
		if endpoint, ok := renderer["navigationEndpoint"].(map[string]any); ok {
			if watch, ok := endpoint["watchEndpoint"].(map[string]any); ok {
				videoID = jsonLDString(watch["videoId"])
			}
		}
	}
	return youtubePlaylistItem{
		VideoID: sanitizeYouTubeVideoID(videoID),
		Title:   firstNonEmpty(youtubeText(renderer["title"]), youtubeText(renderer["longBylineText"])),
		Index:   youtubeRendererIndex(renderer),
	}
}

func sanitizeYouTubeVideoID(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 32 {
		return ""
	}
	for _, ch := range value {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '-' || ch == '_' {
			continue
		}
		return ""
	}
	return value
}

func youtubeText(value any) string {
	switch typed := value.(type) {
	case string:
		return normalizeHTMLText(typed)
	case map[string]any:
		if text := jsonLDString(typed["simpleText"]); text != "" {
			return text
		}
		var parts []string
		if runs, ok := typed["runs"].([]any); ok {
			for _, run := range runs {
				if runMap, ok := run.(map[string]any); ok {
					if text := jsonLDString(runMap["text"]); text != "" {
						parts = append(parts, text)
					}
				}
			}
		}
		return normalizeHTMLText(strings.Join(parts, " "))
	default:
		return ""
	}
}

func youtubeRendererIndex(renderer map[string]any) int {
	if value := youtubeText(renderer["index"]); value != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && parsed > 0 {
			return parsed
		}
	}
	if endpoint, ok := renderer["navigationEndpoint"].(map[string]any); ok {
		if watch, ok := endpoint["watchEndpoint"].(map[string]any); ok {
			if parsed := intFromJSONNumber(watch["index"]); parsed > 0 {
				return parsed
			}
		}
	}
	return 0
}

func intFromJSONNumber(value any) int {
	switch typed := value.(type) {
	case float64:
		if typed > 0 {
			return int(typed)
		}
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil && parsed > 0 {
			return parsed
		}
	}
	return 0
}

func youtubeWatchURL(base *url.URL, videoID string, index int) string {
	next := &url.URL{
		Scheme: "https",
		Host:   "www.youtube.com",
		Path:   "/watch",
	}
	if host := strings.ToLower(base.Hostname()); host == "music.youtube.com" {
		next.Host = "music.youtube.com"
	}
	query := url.Values{}
	query.Set("v", videoID)
	if list := base.Query().Get("list"); list != "" {
		query.Set("list", list)
	}
	if index > 0 {
		query.Set("index", strconv.Itoa(index))
	}
	next.RawQuery = query.Encode()
	return next.String()
}

func youtubePlaylistTitle(item youtubePlaylistItem) string {
	title := normalizeHTMLText(item.Title)
	if item.Index > 0 && title != "" {
		return trimBrowserSourceText(strconv.Itoa(item.Index)+". "+title, 120)
	}
	if title != "" {
		return trimBrowserSourceText(title, 120)
	}
	if item.Index > 0 {
		return "第 " + strconv.Itoa(item.Index) + " 个视频"
	}
	return "YouTube 视频"
}

func isGenericVideoSitePage(parsed *url.URL) bool {
	host := strings.ToLower(parsed.Hostname())
	for _, suffix := range []string{
		"iqiyi.com",
		"youku.com",
		"v.qq.com",
		"mgtv.com",
		"acfun.cn",
		"ixigua.com",
	} {
		if host == suffix || strings.HasSuffix(host, "."+suffix) {
			return true
		}
	}
	return false
}

func genericEpisodePageCandidates(markup string, base *url.URL) []BrowserMediaCandidate {
	candidates := []BrowserMediaCandidate{}
	seen := map[string]bool{}
	for _, anchor := range append(anchorElements(markup), anchorTags(markup)...) {
		if len(candidates) >= maxCastProbeCandidates {
			break
		}
		attrs := htmlTagAttrs(anchor)
		resolved := resolveCastProbeURL(base.String(), attrs["href"])
		if resolved == "" || seen[resolved] || mediaURLPattern.MatchString(resolved) {
			continue
		}
		parsed, err := url.Parse(resolved)
		if err != nil || !sameProbeHost(base, parsed) {
			continue
		}
		title := genericAnchorTitle(anchor, attrs)
		if !looksLikeEpisodeCandidate(parsed, title) {
			continue
		}
		seen[resolved] = true
		candidates = append(candidates, BrowserMediaCandidate{
			URL:   resolved,
			Title: trimBrowserSourceText(firstNonEmpty(title, castTitleFromRawURL(resolved)), 120),
			Type:  "剧集链接",
			Mode:  "page",
		})
	}
	return candidates
}

func sameProbeHost(base *url.URL, target *url.URL) bool {
	return strings.EqualFold(base.Hostname(), target.Hostname())
}

func genericAnchorTitle(anchor string, attrs map[string]string) string {
	title := firstNonEmpty(attrs["title"], attrs["aria-label"], attrs["data-title"])
	if title != "" {
		return normalizeHTMLText(title)
	}
	inner := anchorInnerText(anchor)
	return normalizeHTMLText(inner)
}

func anchorInnerText(anchor string) string {
	start := strings.Index(anchor, ">")
	end := strings.LastIndex(strings.ToLower(anchor), "</a>")
	if start < 0 || end <= start {
		return ""
	}
	text := anchor[start+1 : end]
	text = htmlTagStripPattern.ReplaceAllString(text, " ")
	return text
}

func looksLikeEpisodeCandidate(parsed *url.URL, title string) bool {
	haystack := strings.ToLower(parsed.EscapedPath() + " " + parsed.RawQuery + " " + title)
	return genericEpisodeCandidatePattern.MatchString(haystack)
}

func bilibiliPageURL(base *url.URL, page int) string {
	next := *base
	query := next.Query()
	for _, key := range []string{"spm_id_from", "vd_source", "share_source", "share_medium", "bbid", "ts"} {
		query.Del(key)
	}
	query.Set("p", strconv.Itoa(page))
	next.RawQuery = query.Encode()
	return next.String()
}

func bilibiliPageTitle(fallbackTitle string, page bilibiliPageInfo) string {
	label := "P" + strconv.Itoa(page.Page)
	part := normalizeHTMLText(page.Part)
	if fallbackTitle != "" && part != "" {
		return trimBrowserSourceText(fallbackTitle+" · "+label+" "+part, 120)
	}
	if part != "" {
		return trimBrowserSourceText(label+" "+part, 120)
	}
	if fallbackTitle != "" {
		return trimBrowserSourceText(fallbackTitle+" · "+label, 120)
	}
	return label
}

func firstNonNil(values ...any) any {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func inferCastModeFromURL(raw string) string {
	_, parsed, err := normalizeCastURL(raw)
	if err != nil {
		return ""
	}
	return inferCastMode(parsed)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

var (
	htmlTitlePattern               = regexp.MustCompile(`(?is)<title\b[^>]*>(.*?)</title>`)
	metaTagPattern                 = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	linkTagPattern                 = regexp.MustCompile(`(?is)<link\b[^>]*>`)
	mediaElementTagPattern         = regexp.MustCompile(`(?is)<(?:video|audio|source)\b[^>]*>`)
	anchorTagPattern               = regexp.MustCompile(`(?is)<a\b[^>]*>`)
	anchorElementPattern           = regexp.MustCompile(`(?is)<a\b[^>]*>.*?</a>`)
	jsonLDScriptPattern            = regexp.MustCompile(`(?is)<script\b[^>]*type\s*=\s*["']application/ld\+json["'][^>]*>(.*?)</script>`)
	htmlAttrPattern                = regexp.MustCompile(`(?is)\s([a-zA-Z_:.-]+)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'=<>` + "`" + `]+))`)
	htmlTagStripPattern            = regexp.MustCompile(`(?is)<[^>]+>`)
	scriptURLPattern               = regexp.MustCompile(`(?i)https?:\\?/\\?/[^"' <>()]+`)
	mediaURLPattern                = regexp.MustCompile(`(?i)\.(mp4|m4v|mov|webm|ogv|mp3|m4a|aac|wav|flac|m3u8|mpd)(\?|#|$)`)
	genericEpisodeCandidatePattern = regexp.MustCompile(`(?i)(第\s*\d{1,4}\s*[集话期]|(?:^|[^a-z])ep(?:isode)?\.?\s*\d{1,4}|(?:^|[^a-z])s\d{1,2}e\d{1,4}|/play/|/video/|/watch/|/x/cover/|/album/|/v_|episode|playlist)`)
)

var newCastProbeHTTPClient = func() *http.Client {
	return &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}
