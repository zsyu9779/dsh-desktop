package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestCompareAppVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.1.18", "0.1.18", 0},
		{"0.1.19", "0.1.18", 1},
		{"0.1.18", "0.1.19", -1},
		{"v0.2.0", "0.1.9", 1},
		{"1.0.0", "0.9.9", 1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"1.0.0-rc.2", "1.0.0-rc.10", -1},
		{"1.0.0-beta.2", "1.0.0-beta.10", -1},
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0", "1.0.0+build.5", 0},
		{"not-a-version", "0.1.0", 1},
	}
	for _, tc := range cases {
		if got := compareAppVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("compareAppVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestParseAppSemverRejectsMalformed(t *testing.T) {
	for _, bad := range []string{"", "v", "1.2", "1.2.3.4", "01.2.3", "-rc.1", "1.2.3-"} {
		if _, ok := parseAppSemver(bad); ok {
			t.Errorf("parseAppSemver(%q) unexpectedly succeeded", bad)
		}
	}
}

func TestAppUpdateAssetName(t *testing.T) {
	cases := map[string]string{
		"darwin":  "dsh-desktop-darwin-universal.zip",
		"windows": "dsh-desktop.exe",
		"linux":   "dsh-desktop-linux-amd64.tar.gz",
		"plan9":   "",
	}
	for goos, want := range cases {
		if got := appUpdateAssetName(goos); got != want {
			t.Errorf("appUpdateAssetName(%q) = %q, want %q", goos, got, want)
		}
	}
}

func TestAppUpdateAssetURL(t *testing.T) {
	old := appReleaseDownloadBase
	appReleaseDownloadBase = "https://example.test/download"
	t.Cleanup(func() { appReleaseDownloadBase = old })

	rel := appRelease{Version: "0.1.19", Tag: "v0.1.19"}
	got, err := appUpdateAssetURL(rel)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://example.test/download/v0.1.19/" + appUpdateAssetName(runtime.GOOS)
	if got != want {
		t.Fatalf("appUpdateAssetURL = %q, want %q", got, want)
	}
}

func TestTagFromReleasePath(t *testing.T) {
	cases := map[string]string{
		"/zsyu9779/dsh-desktop/releases/tag/v0.1.19":  "v0.1.19",
		"/zsyu9779/dsh-desktop/releases/tag/v0.1.19/": "v0.1.19",
		"/zsyu9779/dsh-desktop/releases/latest":       "",
		"":                                            "",
	}
	for path, want := range cases {
		if got := tagFromReleasePath(path); got != want {
			t.Errorf("tagFromReleasePath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestFetchLatestAppReleaseFollowsRedirect(t *testing.T) {
	var method, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		http.Redirect(w, r, "/releases/tag/v0.1.19", http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	old := appReleaseLatestURL
	appReleaseLatestURL = srv.URL + "/releases/latest"
	t.Cleanup(func() { appReleaseLatestURL = old })

	rel, err := fetchLatestAppRelease()
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodHead {
		t.Fatalf("expected a HEAD request, got %s", method)
	}
	if path != "/releases/latest" {
		t.Fatalf("unexpected request path %q", path)
	}
	if rel.Version != "0.1.19" || rel.Tag != "v0.1.19" {
		t.Fatalf("unexpected release: %+v", rel)
	}
	if !strings.HasSuffix(rel.URL, "/releases/tag/v0.1.19") {
		t.Fatalf("unexpected release URL %q", rel.URL)
	}
}

func TestFetchLatestAppReleaseErrors(t *testing.T) {
	t.Run("no redirect", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(srv.Close)
		old := appReleaseLatestURL
		appReleaseLatestURL = srv.URL + "/releases/latest"
		t.Cleanup(func() { appReleaseLatestURL = old })
		if _, err := fetchLatestAppRelease(); err == nil {
			t.Fatal("expected an error when GitHub does not redirect")
		}
	})

	t.Run("bad tag", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/releases/tag/not-a-version", http.StatusFound)
		}))
		t.Cleanup(srv.Close)
		old := appReleaseLatestURL
		appReleaseLatestURL = srv.URL + "/releases/latest"
		t.Cleanup(func() { appReleaseLatestURL = old })
		if _, err := fetchLatestAppRelease(); err == nil {
			t.Fatal("expected an error for a malformed release tag")
		}
	})
}

func TestCheckAppUpdateReportsNewerRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/releases/tag/v0.9.9", http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	old := appReleaseLatestURL
	appReleaseLatestURL = srv.URL + "/releases/latest"
	t.Cleanup(func() { appReleaseLatestURL = old })

	info := checkAppUpdate()
	if info.Current != appVersion {
		t.Fatalf("current = %q, want %q", info.Current, appVersion)
	}
	if info.Latest != "0.9.9" || !info.HasUpdate {
		t.Fatalf("unexpected update info: %+v", info)
	}
	if info.Error != "" || info.ReleaseURL == "" {
		t.Fatalf("unexpected error/release URL: %+v", info)
	}
}

func TestCheckAppUpdateReportsSameRelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/releases/tag/v"+appVersion, http.StatusFound)
	}))
	t.Cleanup(srv.Close)
	old := appReleaseLatestURL
	appReleaseLatestURL = srv.URL + "/releases/latest"
	t.Cleanup(func() { appReleaseLatestURL = old })

	info := checkAppUpdate()
	if info.HasUpdate || info.Latest != appVersion {
		t.Fatalf("unexpected update info: %+v", info)
	}
}

func TestCheckAppUpdateReportsNetworkError(t *testing.T) {
	echo := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(echo.Close)
	old := appReleaseLatestURL
	appReleaseLatestURL = echo.URL + "/releases/latest"
	t.Cleanup(func() { appReleaseLatestURL = old })

	info := checkAppUpdate()
	if info.Error == "" || info.HasUpdate || info.Latest != "" {
		t.Fatalf("unexpected update info: %+v", info)
	}
}

func TestDownloadAppUpdate(t *testing.T) {
	payload := []byte("dsh-desktop-update-payload")
	var userAgent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userAgent = r.Header.Get("User-Agent")
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	t.Cleanup(srv.Close)

	dest := filepath.Join(t.TempDir(), "asset.zip")
	var progress []int
	err := downloadAppUpdate(context.Background(), srv.URL, dest, func(pct int) {
		progress = append(progress, pct)
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, payload) {
		t.Fatalf("downloaded %q, want %q", data, payload)
	}
	if len(progress) == 0 || progress[len(progress)-1] != 100 {
		t.Fatalf("expected progress to reach 100, got %v", progress)
	}
	if !strings.HasPrefix(userAgent, "dsh-desktop/") {
		t.Fatalf("unexpected User-Agent %q", userAgent)
	}
}

func TestDownloadAppUpdateRejectsTruncatedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4096")
		_, _ = w.Write([]byte("too short"))
	}))
	t.Cleanup(srv.Close)

	dest := filepath.Join(t.TempDir(), "asset.zip")
	if err := downloadAppUpdate(context.Background(), srv.URL, dest, nil); err == nil {
		t.Fatal("expected an error for a truncated download")
	}
}

func TestDownloadAppUpdateRejectsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	dest := filepath.Join(t.TempDir(), "asset.zip")
	if err := downloadAppUpdate(context.Background(), srv.URL, dest, nil); err == nil {
		t.Fatal("expected an error for a non-200 response")
	}
}

func TestEnclosingAppBundle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("path separators differ on Windows")
	}
	cases := map[string]string{
		"/Applications/dsh-desktop.app/Contents/MacOS/dsh-desktop": "/Applications/dsh-desktop.app",
		"/Users/me/bin/dsh-desktop.app/Contents/MacOS/dsh-desktop": "/Users/me/bin/dsh-desktop.app",
		"/usr/local/bin/dsh-desktop":                               "",
	}
	for exe, want := range cases {
		if got := enclosingAppBundle(exe); got != want {
			t.Errorf("enclosingAppBundle(%q) = %q, want %q", exe, got, want)
		}
	}
}

func TestEnsureDirWritable(t *testing.T) {
	if err := ensureDirWritable(t.TempDir()); err != nil {
		t.Fatalf("expected temp dir to be writable: %v", err)
	}
	if err := ensureDirWritable(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a missing directory")
	}
}

func TestAppVersionMatchesWailsJSON(t *testing.T) {
	raw, err := os.ReadFile("wails.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	info, ok := cfg["info"].(map[string]any)
	if !ok {
		t.Fatal("wails.json has no info block")
	}
	version, _ := info["productVersion"].(string)
	if version != appVersion {
		t.Fatalf("wails.json productVersion = %q, appVersion const = %q; bump both together", version, appVersion)
	}
}

func TestShQuote(t *testing.T) {
	if got, want := shQuote("/tmp/a b"), "'/tmp/a b'"; got != want {
		t.Fatalf("shQuote = %q, want %q", got, want)
	}
	if got, want := shQuote("it's"), "'it'\\''s'"; got != want {
		t.Fatalf("shQuote = %q, want %q", got, want)
	}
}

func TestDarwinUpdateHelperScript(t *testing.T) {
	script := darwinBundleUpdateScript(4242, "/Applications/dsh-desktop.app", "/tmp/work/extracted/dsh-desktop.app", "/tmp/work", "/tmp/update.log")
	for _, want := range []string{
		"PID=4242",
		"'/Applications/dsh-desktop.app'",
		"ditto \"$STAGED\" \"$TARGET\"",
		"open -n \"$TARGET\"",
		"xattr -dr com.apple.quarantine",
		"update-old",
		"/tmp/work/extracted/dsh-desktop.app",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("darwin helper script is missing %q:\n%s", want, script)
		}
	}
	assertUnixScriptSyntax(t, script)
}

func TestLinuxUpdateHelperScript(t *testing.T) {
	script := linuxBinaryUpdateScript(4242, "/opt/dsh-desktop/dsh-desktop", "/tmp/work/extracted/dsh-desktop", "/tmp/work", "/tmp/update.log")
	for _, want := range []string{
		"PID=4242",
		"cp \"$STAGED\" \"$TARGET.update-new\"",
		"mv -f \"$TARGET.update-new\" \"$TARGET\"",
		"nohup \"$TARGET\"",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("linux helper script is missing %q:\n%s", want, script)
		}
	}
	assertUnixScriptSyntax(t, script)
}

func TestWindowsUpdateHelperScript(t *testing.T) {
	script := windowsBinaryUpdateScript(4242, "C:\\Apps\\dsh-desktop.exe", "C:\\Temp\\dsh-desktop.exe", "C:\\Temp\\work", "C:\\Temp\\update.log")
	for _, want := range []string{
		"set \"PID=4242\"",
		"move /Y \"%STAGED%\" \"%TARGET%\"",
		"start \"\" \"%TARGET%\"",
		"tasklist",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("windows helper script is missing %q:\n%s", want, script)
		}
	}
	if !strings.Contains(script, "\r\n") {
		t.Fatal("windows helper script must use CRLF line endings")
	}
}

func assertUnixScriptSyntax(t *testing.T, script string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not available")
	}
	path := filepath.Join(t.TempDir(), "helper.sh")
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sh, "-n", path).CombinedOutput(); err != nil {
		t.Fatalf("helper script has a syntax error: %v (%s)", err, out)
	}
}

// The update protocol spans Go and the shell frontend: the event name, the
// binding names and the DOM ids cannot be imported from the other side, so pin
// both halves here.
func TestAppUpdateFrontendContract(t *testing.T) {
	htmlRaw, err := os.ReadFile("frontend/index.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(htmlRaw)
	updateAt := strings.Index(html, "id=\"app-update\"")
	if updateAt < 0 {
		t.Fatal("frontend/index.html is missing the app-update control")
	}
	for _, id := range []string{"id=\"btn-app-update\"", "id=\"app-update-progress\"", "id=\"app-update-progress-bar\""} {
		if !strings.Contains(html, id) {
			t.Fatalf("frontend/index.html is missing %s", id)
		}
	}
	// The control must live outside the splash, otherwise it disappears as soon
	// as the DSH iframe is shown.
	panelAt := strings.Index(html, "id=\"remote-panel\"")
	if panelAt < 0 || updateAt < panelAt {
		t.Fatal("the update control must be placed after the persistent remote panel block")
	}

	scriptRaw, err := os.ReadFile("frontend/src/main.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptRaw)
	for _, want := range []string{"app-update", "StartAppUpdate", "CheckAppUpdate"} {
		if !strings.Contains(script, want) {
			t.Fatalf("frontend/src/main.js is missing %q", want)
		}
	}
}

// TestCheckAppUpdateLive hits the real GitHub release page. It is opt-in so the
// default test run stays offline: DSH_UPDATE_LIVE=1 go test -run TestCheckAppUpdateLive .
func TestCheckAppUpdateLive(t *testing.T) {
	if os.Getenv("DSH_UPDATE_LIVE") != "1" {
		t.Skip("set DSH_UPDATE_LIVE=1 to query GitHub")
	}
	info := checkAppUpdate()
	if info.Error != "" {
		t.Fatalf("live update check failed: %s", info.Error)
	}
	if info.Current != appVersion || info.Latest == "" {
		t.Fatalf("unexpected live update info: %+v", info)
	}
}
