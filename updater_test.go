package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.7", "1.0.8", -1},
		{"v1.0.7", "1.0.7", 0},
		{"1.1.0", "1.0.9", 1},
		{"2.0", "1.9.9", 1},
		{"1.0.7-beta", "1.0.8", -1},
	}
	for _, tc := range cases {
		if got := compareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestPickReleaseAsset(t *testing.T) {
	assets := []ghReleaseAsset{
		{Name: "Vaio-Paket-v1.1.0.zip", BrowserDownloadURL: "https://example.com/win.zip"},
		{Name: "vaio_agent.exe", BrowserDownloadURL: "https://example.com/vaio_agent.exe"},
		{Name: "vaio-agent-debian-i386-v1.1.0.tar.gz", BrowserDownloadURL: "https://example.com/debian.tar.gz"},
	}
	name, url := pickReleaseAsset(assets, "linux", "386")
	if name != "vaio-agent-debian-i386-v1.1.0.tar.gz" || url != "https://example.com/debian.tar.gz" {
		t.Fatalf("linux asset = %q (%q)", name, url)
	}
	name, url = pickReleaseAsset(assets, "windows", "386")
	if name != "vaio_agent.exe" || url != "https://example.com/vaio_agent.exe" {
		t.Fatalf("windows asset = %q (%q)", name, url)
	}
}

func TestCheckForUpdatesFromMock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(ghRelease{
			TagName: "v1.1.0",
			HTMLURL: "https://github.com/tayfuntuna87/vaioagent/releases/tag/v1.1.0",
			Body:    "Native Linux X11 GUI and update checker.",
			Assets: []ghReleaseAsset{
				{Name: "vaio-agent-debian-i386-v1.1.0.tar.gz", BrowserDownloadURL: "https://github.com/tayfuntuna87/vaioagent/releases/download/v1.1.0/vaio-agent-debian-i386-v1.1.0.tar.gz"},
			},
		})
	}))
	defer srv.Close()

	info, err := checkForUpdatesFrom(srv.URL, "1.0.7", "linux", "386")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !info.UpdateAvail || info.LatestVersion != "1.1.0" || info.AssetName != "vaio-agent-debian-i386-v1.1.0.tar.gz" {
		t.Fatalf("unexpected info: %+v", info)
	}
}
