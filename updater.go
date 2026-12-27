package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	updateRepoOwner  = "tayfuntuna87"
	updateRepoName   = "vaioagent"
	updateAPIURL     = "https://api.github.com/repos/" + updateRepoOwner + "/" + updateRepoName + "/releases/latest"
	updateReleaseURL = "https://github.com/" + updateRepoOwner + "/" + updateRepoName + "/releases"
)

type updateInfo struct {
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	UpdateAvail    bool   `json:"update_available"`
	ReleaseURL     string `json:"release_url"`
	DownloadURL    string `json:"download_url"`
	AssetName      string `json:"asset_name"`
	ReleaseNotes   string `json:"release_notes"`
}

type updateDownloadResult struct {
	Downloaded bool   `json:"downloaded"`
	Installed  bool   `json:"installed"`
	Restarting bool   `json:"restarting,omitempty"`
	Path       string `json:"path,omitempty"`
	URL        string `json:"url"`
	Message    string `json:"message"`
}

type ghReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type ghRelease struct {
	TagName string           `json:"tag_name"`
	HTMLURL string           `json:"html_url"`
	Body    string           `json:"body"`
	Assets  []ghReleaseAsset `json:"assets"`
}

var updateHTTPClient = &http.Client{
	Timeout: 25 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	},
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if idx := strings.IndexAny(v, "-+"); idx >= 0 {
		v = v[:idx]
	}
	return v
}

// compareVersions returns -1 if a < b, 0 if equal, 1 if a > b.
func compareVersions(a, b string) int {
	pa := strings.Split(normalizeVersion(a), ".")
	pb := strings.Split(normalizeVersion(b), ".")
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var na, nb int
		if i < len(pa) {
			na, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			nb, _ = strconv.Atoi(pb[i])
		}
		if na < nb {
			return -1
		}
		if na > nb {
			return 1
		}
	}
	return 0
}

func pickReleaseAsset(assets []ghReleaseAsset, goos, goarch string) (string, string) {
	bestScore := 0
	var bestName, bestURL string
	for _, a := range assets {
		if !strings.HasPrefix(a.BrowserDownloadURL, "https://") {
			continue
		}
		low := strings.ToLower(a.Name)
		score := 0
		if goos == "linux" {
			if strings.Contains(low, "windows") || strings.HasSuffix(low, ".exe") || strings.HasSuffix(low, ".zip") {
				continue
			}
			if strings.Contains(low, "debian") || strings.Contains(low, "antix") || strings.Contains(low, "linux") {
				score += 10
			}
			if goarch == "386" && (strings.Contains(low, "i386") || strings.Contains(low, "386") || strings.Contains(low, "x86")) {
				score += 8
			}
			if strings.HasSuffix(low, ".tar.gz") || strings.HasSuffix(low, ".tgz") {
				score += 6
			} else if strings.Contains(low, "vaio_agent") {
				score += 4
			}
		} else if goos == "windows" {
			if strings.Contains(low, "linux") || strings.Contains(low, "debian") || strings.HasSuffix(low, ".tar.gz") {
				continue
			}
			if strings.HasSuffix(low, ".exe") {
				score += 12
			} else if strings.HasSuffix(low, ".zip") {
				score += 8
			}
			if strings.Contains(low, "vaio") {
				score += 4
			}
		}
		if score > bestScore {
			bestScore = score
			bestName = a.Name
			bestURL = a.BrowserDownloadURL
		}
	}
	return bestName, bestURL
}

func checkForUpdates() (updateInfo, error) {
	return checkForUpdatesFrom(updateAPIURL, appVersion, runtime.GOOS, runtime.GOARCH)
}

func checkForUpdatesFrom(apiURL, current, goos, goarch string) (updateInfo, error) {
	info := updateInfo{
		CurrentVersion: normalizeVersion(current),
		LatestVersion:  normalizeVersion(current),
		ReleaseURL:     updateReleaseURL,
	}
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "vaio-agent/"+info.CurrentVersion)

	res, err := updateHTTPClient.Do(req)
	if err != nil {
		return info, fmt.Errorf("network error: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusNotFound {
		// No GitHub releases published yet.
		return info, nil
	}
	if res.StatusCode != http.StatusOK {
		return info, fmt.Errorf("HTTP %d", res.StatusCode)
	}

	var rel ghRelease
	if err := json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&rel); err != nil {
		return info, fmt.Errorf("invalid release response")
	}
	if rel.TagName != "" {
		info.LatestVersion = normalizeVersion(rel.TagName)
	}
	if rel.HTMLURL != "" {
		info.ReleaseURL = rel.HTMLURL
	}
	info.ReleaseNotes = strings.TrimSpace(rel.Body)
	if len(info.ReleaseNotes) > 900 {
		info.ReleaseNotes = info.ReleaseNotes[:900] + "…"
	}
	info.UpdateAvail = compareVersions(info.CurrentVersion, info.LatestVersion) < 0
	info.AssetName, info.DownloadURL = pickReleaseAsset(rel.Assets, goos, goarch)
	return info, nil
}

func userDownloadDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		if cwd, e := os.Getwd(); e == nil {
			return cwd
		}
		return "."
	}
	dl := filepath.Join(home, "Downloads")
	if st, err := os.Stat(dl); err == nil && st.IsDir() {
		return dl
	}
	return home
}

func extractLinuxBinaryFromTarGz(data []byte) ([]byte, bool) {
	gr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	for {
		hdr, err := tr.Next()
		if err != nil {
			return nil, false
		}
		base := filepath.Base(hdr.Name)
		if hdr.Typeflag == tar.TypeReg && (base == "vaio_agent" || base == "vaio_agent_linux_x86") {
			bin, err := io.ReadAll(io.LimitReader(tr, 64<<20))
			if err == nil && len(bin) > 4 && bytes.Equal(bin[:4], []byte{0x7f, 'E', 'L', 'F'}) {
				return bin, true
			}
		}
	}
}

func tryReplaceLinuxExecutable(bin []byte) (string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	if realExe, err := filepath.EvalSymlinks(exe); err == nil {
		exe = realExe
	}
	tmp := exe + ".new"
	if err := os.WriteFile(tmp, bin, 0755); err != nil {
		return "", false
	}
	if err := os.Rename(tmp, exe); err != nil {
		_ = os.Remove(tmp)
		return "", false
	}
	return exe, true
}

func downloadOrInstallUpdate(info updateInfo) updateDownloadResult {
	fallbackURL := info.ReleaseURL
	if fallbackURL == "" {
		fallbackURL = updateReleaseURL
	}
	if info.DownloadURL == "" || !strings.HasPrefix(info.DownloadURL, "https://") {
		openPage(fallbackURL)
		return updateDownloadResult{
			URL:     fallbackURL,
			Message: T("Opened download page in browser."),
		}
	}

	req, err := http.NewRequest("GET", info.DownloadURL, nil)
	if err != nil {
		openPage(fallbackURL)
		return updateDownloadResult{URL: fallbackURL, Message: T("Opened download page in browser.")}
	}
	req.Header.Set("User-Agent", "vaio-agent/"+normalizeVersion(appVersion))

	dlClient := &http.Client{
		Timeout:   90 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}},
	}
	res, err := dlClient.Do(req)
	if err != nil || res.StatusCode != http.StatusOK {
		if res != nil {
			res.Body.Close()
		}
		openPage(fallbackURL)
		return updateDownloadResult{URL: fallbackURL, Message: T("Download failed. Opened release page in browser.")}
	}
	defer res.Body.Close()

	data, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil || len(data) == 0 {
		openPage(fallbackURL)
		return updateDownloadResult{URL: fallbackURL, Message: T("Download failed. Opened release page in browser.")}
	}

	// On Linux, extract the new ELF binary and spawn a detached self-updater that closes & relaunches Vaio Agent.
	if runtime.GOOS == "linux" {
		var bin []byte
		if strings.HasSuffix(strings.ToLower(info.AssetName), ".tar.gz") || strings.HasSuffix(strings.ToLower(info.AssetName), ".tgz") {
			if extracted, ok := extractLinuxBinaryFromTarGz(data); ok {
				bin = extracted
			}
		} else if len(data) > 4 && bytes.Equal(data[:4], []byte{0x7f, 'E', 'L', 'F'}) {
			bin = data
		}
		if len(bin) > 0 {
			if exe, ok := startSelfUpdateAndRestart(bin); ok {
				return updateDownloadResult{
					Downloaded: true,
					Installed:  true,
					Restarting: true,
					Path:       exe,
					URL:        fallbackURL,
					Message:    T("Updating and restarting Vaio Agent…"),
				}
			}
		}
	}

	// On Windows, if we downloaded the .exe directly, spawn a detached batch updater to swap & relaunch.
	if runtime.GOOS == "windows" && strings.HasSuffix(strings.ToLower(info.AssetName), ".exe") && len(data) > 2 && data[0] == 'M' && data[1] == 'Z' {
		if exe, ok := startSelfUpdateAndRestart(data); ok {
			return updateDownloadResult{
				Downloaded: true,
				Installed:  true,
				Restarting: true,
				Path:       exe,
				URL:        fallbackURL,
				Message:    T("Updating and restarting Vaio Agent…"),
			}
		}
	}

	// Fallback: save to Downloads folder and provide clear path.
	name := info.AssetName
	if name == "" {
		name = "vaio-agent-v" + info.LatestVersion
	}
	name = filepath.Base(name)
	dest := filepath.Join(userDownloadDir(), name)
	mode := os.FileMode(0644)
	if runtime.GOOS == "linux" && !strings.Contains(name, ".") {
		mode = 0755
	}
	if err := os.WriteFile(dest, data, mode); err != nil {
		openPage(fallbackURL)
		return updateDownloadResult{URL: fallbackURL, Message: T("Could not save file. Opened release page in browser.")}
	}
	return updateDownloadResult{
		Downloaded: true,
		Installed:  false,
		Path:       dest,
		URL:        fallbackURL,
		Message:    T("Downloaded to: ") + dest,
	}
}
