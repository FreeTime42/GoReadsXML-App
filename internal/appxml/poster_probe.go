package appxml

import (
	"bytes"
	"context"
	"crypto/sha1" // #nosec G505
	"encoding/hex"
	"fmt"
	"image"
	_ "image/gif"  // register GIF decoder for image.Decode
	_ "image/jpeg" // register JPEG decoder for image.Decode
	_ "image/png"  // register PNG decoder for image.Decode
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var reBBImgTag = regexp.MustCompile(`(?i)\[img(?:=[^\]]*)?\]\s*(https?://[^\s\[]+?)\s*\[/img\]`)
var reRawImgHTTP = regexp.MustCompile("(?i)https?://[^\\s<>\"'\\]]+")
var reImgBan = regexp.MustCompile(`(?i)^https?://imageban\.ru/show/(\d{4}/\d{2}/\d{2}/[a-z0-9]+)/([a-z0-9]+)`)
var reFastPic = regexp.MustCompile(`(?i)^https?://fastpic\.(?:ru|org)/view/(\d+)/(\d{4}/\d{2}\d{2})/([a-z0-9]+)\.([a-z]+)\.html`)
var reImgFileExt = regexp.MustCompile("(?i)\\.(?:jpg|jpeg|png|webp)(?:\\?.*)?\x24")
var reFastPicExt = regexp.MustCompile("(?i)\\.(?:jpg|png|webp)(\\?.*)?\x24")
var reSkipBanner = regexp.MustCompile(`(?i)(?:vndb|jlist|getchu|banner|button|logo|icon|flag|rutracker\.org/forum|static\.t-ru\.org|noimage|hotlink|forbidden|deleted)`)

var imgDiskMu sync.Mutex
var proxyHTTP = &http.Client{Timeout: 4500 * time.Millisecond}

func normalizeFastPicURL(u string) string {
	low := strings.ToLower(u)
	if strings.Contains(low, "fastpic.") && strings.Contains(low, "/big/") {
		s := strings.Replace(u, "/big/", "/thumb/", 1)
		return reFastPicExt.ReplaceAllString(s, ".jpeg$1")
	}
	return u
}

func extractCandidateImages(rawTxt string) []string {
	var rawURLs []string
	for _, m := range reBBImgTag.FindAllStringSubmatch(rawTxt, -1) {
		if len(m) > 1 {
			rawURLs = append(rawURLs, normalizeFastPicURL(m[1]))
		}
	}
	for _, u := range reRawImgHTTP.FindAllString(rawTxt, -1) {
		if m := reImgBan.FindStringSubmatch(u); len(m) == 3 {
			rawURLs = append(rawURLs, "https://imageban.ru/out/"+m[1]+"/"+m[2])
		} else if m := reFastPic.FindStringSubmatch(u); len(m) == 5 && len(m[3]) >= 2 {
			h := m[3]
			rawURLs = append(rawURLs, "https://i"+m[1]+".fastpic.org/thumb/"+m[2]+"/"+h[len(h)-2:]+"/"+h+".jpeg")
		} else if reImgFileExt.MatchString(u) {
			rawURLs = append(rawURLs, normalizeFastPicURL(u))
		}
	}
	seen := make(map[string]bool, len(rawURLs))
	out := make([]string, 0, min(len(rawURLs), 24))
	for _, u := range rawURLs {
		clean := strings.TrimSpace(u)
		if clean == "" || reSkipBanner.MatchString(clean) || seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
		if len(out) >= 24 {
			break
		}
	}
	return out
}

func isSolidColorImage(img image.Image) bool {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return true
	}
	r0, g0, b0, a0 := img.At(b.Min.X+w/2, b.Min.Y+h/2).RGBA()
	for gy := 1; gy <= 5; gy++ {
		y := b.Min.Y + (h*gy)/6
		for gx := 1; gx <= 5; gx++ {
			x := b.Min.X + (w*gx)/6
			r, g, bl, a := img.At(x, y).RGBA()
			if r != r0 || g != g0 || bl != b0 || a != a0 {
				return false
			}
		}
	}
	return true
}

func refererForImageHost(imgURL string) string {
	if strings.Contains(strings.ToLower(imgURL), "imageban.") {
		return "https://imageban.ru/"
	}
	return "https://fastpic.org/"
}

func isAllowedProxyImageURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "fastpic.org" || strings.HasSuffix(host, ".fastpic.org") ||
		host == "fastpic.ru" || strings.HasSuffix(host, ".fastpic.ru") ||
		host == "imageban.ru" || strings.HasSuffix(host, ".imageban.ru")
}

func sanitizeCacheFolderID(rawID, rawHash string) string {
	if n, err := strconv.Atoi(strings.TrimSpace(rawID)); err == nil && n > 0 {
		return strconv.Itoa(n)
	}
	cleanHash := strings.ToUpper(strings.TrimSpace(rawHash))
	if cleanHash != "" {
		var b strings.Builder
		for i := 0; i < len(cleanHash); i++ {
			c := cleanHash[i]
			if (c >= '0' && c <= '9') || (c >= 'A' && c <= 'F') {
				b.WriteByte(c)
			}
		}
		if b.Len() >= 8 {
			return "h_" + b.String()
		}
	}
	return ""
}

func imgCacheDirForID(rootDir, folderID string) string {
	return filepath.Join(rootDir, "local_data", "img_cache", folderID)
}

func listCachedImageURLs(rootDir, folderID string) []string {
	if folderID == "" {
		return nil
	}
	entries, err := os.ReadDir(imgCacheDirForID(rootDir, folderID))
	if err != nil || len(entries) == 0 {
		return nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" || ext == ".webp" {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := make([]string, 0, len(names))
	for _, name := range names {
		out = append(out, "/api/xml/img_cache/"+url.PathEscape(folderID)+"/"+url.PathEscape(name))
	}
	return out
}

func validateCleanImageBytes(ct string, data []byte) bool {
	if len(data) < 4096 {
		return false
	}
	if strings.Contains(ct, "webp") {
		return true
	}
	cfg, _, cfgErr := image.DecodeConfig(bytes.NewReader(data))
	if cfgErr != nil || cfg.Width < 80 || cfg.Height < 60 || cfg.Width > cfg.Height*3 || cfg.Height*2 > cfg.Width*5 {
		return false
	}
	img, _, decErr := image.Decode(bytes.NewReader(data))
	if decErr != nil {
		return false
	}
	return !isSolidColorImage(img)
}

func downloadCleanImage(ctx context.Context, targetURL string) (string, []byte, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil) // #nosec G704
	if err != nil {
		return "", nil, false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	req.Header.Set("Referer", refererForImageHost(targetURL))
	resp, err := proxyHTTP.Do(req) // #nosec G107,G704
	if err != nil {
		return "", nil, false
	}
	defer func() { _ = resp.Body.Close() }()
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(ct, "image/") {
		return "", nil, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil || !validateCleanImageBytes(ct, body) {
		return "", nil, false
	}
	return ct, body, true
}

func urlHashPrefix(rawURL string) string {
	sum := sha1.Sum([]byte(rawURL)) // #nosec G401
	return hex.EncodeToString(sum[:])[:12]
}

func saveImageToDiskCache(rootDir, folderID, rawURL, ct string, data []byte) string {
	if folderID == "" {
		return ""
	}
	imgDiskMu.Lock()
	defer imgDiskMu.Unlock()
	dir := imgCacheDirForID(rootDir, folderID)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return ""
	}
	prefix := urlHashPrefix(rawURL)
	if existing, err := os.ReadDir(dir); err == nil {
		for _, e := range existing {
			if !e.IsDir() && strings.Contains(e.Name(), "_"+prefix+".") {
				return "/api/xml/img_cache/" + url.PathEscape(folderID) + "/" + url.PathEscape(e.Name())
			}
		}
	}
	ext := ".jpg"
	switch {
	case strings.Contains(ct, "png"):
		ext = ".png"
	case strings.Contains(ct, "gif"):
		ext = ".gif"
	case strings.Contains(ct, "webp"):
		ext = ".webp"
	}
	entries, _ := os.ReadDir(dir)
	fileName := fmt.Sprintf("%02d_%s%s", len(entries)+1, prefix, ext)
	if err := os.WriteFile(filepath.Join(dir, fileName), data, 0o600); err != nil {
		return ""
	}
	return "/api/xml/img_cache/" + url.PathEscape(folderID) + "/" + url.PathEscape(fileName)
}

func findCachedByURL(rootDir, folderID, rawURL string) (string, []byte, bool) {
	if folderID == "" {
		return "", nil, false
	}
	dir := imgCacheDirForID(rootDir, folderID)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, false
	}
	prefix := "_" + urlHashPrefix(rawURL) + "."
	for _, e := range entries {
		if e.IsDir() || !strings.Contains(e.Name(), prefix) {
			continue
		}
		data, rErr := os.ReadFile(filepath.Join(dir, e.Name())) // #nosec G304
		if rErr != nil || len(data) < 4096 {
			continue
		}
		ct := "image/jpeg"
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".png":
			ct = "image/png"
		case ".gif":
			ct = "image/gif"
		case ".webp":
			ct = "image/webp"
		}
		return ct, data, true
	}
	return "", nil, false
}

func probeAndCacheImages(ctx context.Context, rootDir, folderID string, urls []string) []string {
	if len(urls) == 0 {
		return nil
	}
	type itemRes struct {
		localURL string
		ok       bool
	}
	results := make([]itemRes, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		wg.Add(1)
		go func(idx int, target string) {
			defer wg.Done()
			ct, body, ok := downloadCleanImage(ctx, target)
			if !ok {
				if alt := normalizeFastPicURL(target); alt != target {
					ct, body, ok = downloadCleanImage(ctx, alt)
				}
			}
			if !ok {
				return
			}
			if folderID != "" {
				if savedURL := saveImageToDiskCache(rootDir, folderID, target, ct, body); savedURL != "" {
					results[idx] = itemRes{localURL: savedURL, ok: true}
					return
				}
			}
			results[idx] = itemRes{localURL: target, ok: true}
		}(i, u)
	}
	wg.Wait()
	var live []string
	for _, r := range results {
		if r.ok && r.localURL != "" {
			live = append(live, r.localURL)
		}
	}
	return live
}

func serveCachedImageFile(w http.ResponseWriter, r *http.Request) {
	rawID := strings.TrimSpace(r.PathValue("id"))
	rawFile := strings.TrimSpace(r.PathValue("file"))
	folderID := sanitizeCacheFolderID(rawID, strings.TrimPrefix(rawID, "h_"))
	if folderID == "" || rawFile == "" || strings.Contains(rawFile, "..") || strings.ContainsAny(rawFile, `/\`) {
		http.NotFound(w, r)
		return
	}
	data, err := os.ReadFile(filepath.Join(imgCacheDirForID(resolveProjectRoot(), folderID), rawFile)) // #nosec G304
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ct := "image/jpeg"
	switch strings.ToLower(filepath.Ext(rawFile)) {
	case ".png":
		ct = "image/png"
	case ".gif":
		ct = "image/gif"
	case ".webp":
		ct = "image/webp"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(data) // #nosec G705
}

func serveProxyImage(w http.ResponseWriter, r *http.Request) {
	target := strings.TrimSpace(r.URL.Query().Get("url"))
	if !isAllowedProxyImageURL(target) {
		http.Error(w, "forbidden host", http.StatusBadRequest)
		return
	}
	rootDir := resolveProjectRoot()
	folderID := sanitizeCacheFolderID(r.URL.Query().Get("id"), r.URL.Query().Get("hash"))

	if ct, data, ok := findCachedByURL(rootDir, folderID, target); ok {
		w.Header().Set("Content-Type", ct)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(data) // #nosec G705
		return
	}

	ct, body, fetched := downloadCleanImage(r.Context(), target)
	if !fetched {
		if alt := normalizeFastPicURL(target); alt != target {
			ct, body, fetched = downloadCleanImage(r.Context(), alt)
		}
	}
	if !fetched {
		http.NotFound(w, r)
		return
	}

	if folderID != "" {
		_ = saveImageToDiskCache(rootDir, folderID, target, ct, body)
	}

	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(body) // #nosec G705
}

func (s *Server) registerPosterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/xml/img_cache/{id}/{file}", serveCachedImageFile)
	mux.HandleFunc("GET /api/xml/img_proxy", serveProxyImage)
	mux.HandleFunc("GET /api/xml/poster", func(w http.ResponseWriter, r *http.Request) {
		hash := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("hash")))
		forum := strings.TrimSpace(r.URL.Query().Get("forum"))
		rawID := strings.TrimSpace(r.URL.Query().Get("id"))
		if hash == "" && rawID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"images": []string{}})
			return
		}
		rootDir := resolveProjectRoot()
		folderID := sanitizeCacheFolderID(rawID, hash)

		card, err := ReadTorrentInfoCard(r.Context(), rootDir, hash, forum)
		if err != nil {
			if cached := listCachedImageURLs(rootDir, folderID); len(cached) > 0 {
				writeJSON(w, http.StatusOK, map[string]any{"images": cached, "cached": true})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"images": []string{}})
			return
		}
		if resolved := sanitizeCacheFolderID(card.ID, hash); resolved != "" {
			folderID = resolved
		}

		candidates := extractCandidateImages(card.Content)
		cached := listCachedImageURLs(rootDir, folderID)
		if len(cached) > 0 && len(cached) >= len(candidates) {
			writeJSON(w, http.StatusOK, map[string]any{"images": cached, "cached": true})
			return
		}

		var missing []string
		for _, u := range candidates {
			if _, _, ok := findCachedByURL(rootDir, folderID, u); !ok {
				missing = append(missing, u)
			}
		}
		if len(missing) > 0 {
			_ = probeAndCacheImages(r.Context(), rootDir, folderID, missing)
			cached = listCachedImageURLs(rootDir, folderID)
		}
		if len(cached) == 0 {
			cached = []string{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"images": cached, "cached": false})
	})
}
