package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// ReleaseInfo reports the result of checking GitHub Releases for a newer version.
type ReleaseInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	UpdateAvail    bool   `json:"updateAvailable"`
	DownloadURL    string `json:"downloadUrl,omitempty"`
	Notes          string `json:"notes,omitempty"`
	Message        string `json:"message,omitempty"`
}

// CheckGitHub queries GitHub's public latest release API for owner/repo.
func CheckGitHub(ctx context.Context, repo, currentVersion string) ReleaseInfo {
	repo = strings.TrimSpace(repo)
	if repo == "" || !strings.Contains(repo, "/") {
		return ReleaseInfo{
			CurrentVersion: currentVersion,
			LatestVersion:  currentVersion,
			Message:        "Đang chạy DeckHop v" + currentVersion + " (nhập GitHub owner/repo trong Cài đặt để kiểm tra tự động)",
		}
	}
	client := &http.Client{Timeout: 6 * time.Second}
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return ReleaseInfo{CurrentVersion: currentVersion, Message: err.Error()}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "DeckHop/"+currentVersion)
	resp, err := client.Do(req)
	if err != nil {
		return ReleaseInfo{CurrentVersion: currentVersion, Message: "Không thể kết nối GitHub Releases"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ReleaseInfo{CurrentVersion: currentVersion, Message: fmt.Sprintf("Chưa có bản phát hành trên %s (HTTP %d)", repo, resp.StatusCode)}
	}
	var rel struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Body    string `json:"body"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 256<<10)).Decode(&rel) != nil {
		return ReleaseInfo{CurrentVersion: currentVersion, Message: "Dữ liệu phát hành không hợp lệ"}
	}
	latest := strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
	newer := IsNewer(currentVersion, latest)
	msg := "Bạn đang dùng phiên bản mới nhất (v" + currentVersion + ")"
	if newer {
		msg = fmt.Sprintf("Có bản mới v%s! Tải tại GitHub Releases.", latest)
	}
	notes := rel.Body
	if len([]rune(notes)) > 300 {
		notes = string([]rune(notes)[:300]) + "…"
	}
	return ReleaseInfo{
		CurrentVersion: currentVersion,
		LatestVersion:  latest,
		UpdateAvail:    newer,
		DownloadURL:    rel.HTMLURL,
		Notes:          notes,
		Message:        msg,
	}
}

// IsNewer returns true when semantic version latest > current.
func IsNewer(current, latest string) bool {
	c := parseSemver(current)
	l := parseSemver(latest)
	for i := range 3 {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parseSemver(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, _ := strconv.Atoi(parts[i])
		out[i] = n
	}
	return out
}
