package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// appVersion is the dsh-desktop release this binary was built from. Wails reads
// the public version from wails.json (info.productVersion) when it writes the
// platform bundle, and the Go side needs the same number for the update check,
// so TestAppVersionMatchesWailsJSON keeps the pair in sync.
const appVersion = "0.1.19"

const (
	// appReleaseProject is the GitHub repository that publishes dsh-desktop.
	appReleaseProject = "zsyu9779/dsh-desktop"

	// appUpdateEventName is the event the shell frontend renders; the name is
	// part of the frontend/backend contract (frontend/src/main.js).
	appUpdateEventName = "app-update"

	// appUpdateStageDir lives under stateDir(); staged downloads are removed
	// before every attempt and after a successful install.
	appUpdateStageDir = "updates"
)

// App-update state vocabulary. Only latest/downloading/installing/restarting/
// error are pushed through appUpdateEvent.State; the frontend renders idle,
// checking and available locally from CheckAppUpdate's result.
const (
	appUpdateIdle        = "idle" // frontend only
	appUpdateChecking    = "checking"
	appUpdateLatest      = "latest"
	appUpdateAvailable   = "available" // frontend only
	appUpdateDownloading = "downloading"
	appUpdateInstalling  = "installing"
	appUpdateRestarting  = "restarting"
	appUpdateError       = "error"
)

// These URLs are variables so tests can point them at an httptest server.
var (
	// GitHub redirects the "latest release" page to /releases/tag/<tag>. Reading
	// that redirect avoids the unauthenticated GitHub API (60 requests/hour per
	// IP) and needs no token.
	appReleaseLatestURL = "https://github.com/" + appReleaseProject + "/releases/latest"

	// Release downloads use the tag path GitHub publishes, e.g.
	// https://github.com/zsyu9779/dsh-desktop/releases/download/v0.1.18/<asset>.
	appReleaseDownloadBase = "https://github.com/" + appReleaseProject + "/releases/download"
)

var (
	appReleaseHTTPClient  = &http.Client{Timeout: 15 * time.Second}
	appDownloadHTTPClient = &http.Client{Timeout: 30 * time.Minute}
)

// appUpdateRun serializes update attempts: only one download/install may run at
// a time.
var appUpdateRun struct {
	mu      sync.Mutex
	running bool
}

// appRelease is the newest published dsh-desktop release.
type appRelease struct {
	Version string // without the leading v, e.g. "0.1.18"
	Tag     string // as published, e.g. "v0.1.18"
	URL     string // release page, used for "查看更新说明"
}

// appUpdateInfo is the payload of CheckAppUpdate and the base fields of every
// app-update event.
type appUpdateInfo struct {
	Current    string `json:"current"`
	Latest     string `json:"latest"`
	HasUpdate  bool   `json:"hasUpdate"`
	ReleaseURL string `json:"releaseUrl,omitempty"`
	Error      string `json:"error,omitempty"`
}

// appUpdateEvent is pushed to the frontend while an update runs.
type appUpdateEvent struct {
	State     string `json:"state"`
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	HasUpdate bool   `json:"hasUpdate"`
	Progress  int    `json:"progress"`
	Message   string `json:"message"`
	Error     string `json:"error,omitempty"`
}

// appUpdateTarget is the file or bundle the helper process replaces once this
// process exits.
type appUpdateTarget struct {
	Path     string
	IsBundle bool
}

// AppVersion returns the dsh-desktop version this binary was built from.
func (a *App) AppVersion() string {
	return appVersion
}

// CheckAppUpdate queries GitHub for the newest dsh-desktop release and reports
// whether this build is behind it. Network errors land in Error instead of as
// a Go error so the UI can show a retryable state without a dialog.
func (a *App) CheckAppUpdate() appUpdateInfo {
	return checkAppUpdate()
}

// StartAppUpdate downloads and installs the newest release in the background,
// then restarts the app. Progress is pushed through the app-update event.
func (a *App) StartAppUpdate() error {
	appUpdateRun.mu.Lock()
	if appUpdateRun.running {
		appUpdateRun.mu.Unlock()
		return errors.New("自动更新已在进行中")
	}
	appUpdateRun.running = true
	appUpdateRun.mu.Unlock()
	go a.runAppUpdate()
	return nil
}

// checkAppUpdate is the synchronous check shared by the binding and the
// background runner.
func checkAppUpdate() appUpdateInfo {
	info := appUpdateInfo{Current: appVersion}
	rel, err := fetchLatestAppRelease()
	if err != nil {
		info.Error = err.Error()
		return info
	}
	info.Latest = rel.Version
	info.ReleaseURL = rel.URL
	info.HasUpdate = compareAppVersions(rel.Version, appVersion) > 0
	return info
}

// fetchLatestAppRelease follows the release-page redirect and parses the tag out
// of the resulting URL.
func fetchLatestAppRelease() (appRelease, error) {
	req, err := http.NewRequest(http.MethodHead, appReleaseLatestURL, nil)
	if err != nil {
		return appRelease{}, err
	}
	req.Header.Set("User-Agent", "dsh-desktop/"+appVersion)
	req.Header.Set("Accept", "text/html,application/xhtml+xml")

	client := *appReleaseHTTPClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	resp, err := client.Do(req)
	if err != nil {
		return appRelease{}, fmt.Errorf("无法访问 GitHub Releases: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 300 || resp.StatusCode >= 400 {
		return appRelease{}, fmt.Errorf("GitHub Releases 返回 %s", resp.Status)
	}
	location := strings.TrimSpace(resp.Header.Get("Location"))
	if location == "" {
		return appRelease{}, errors.New("GitHub Releases 未返回跳转地址")
	}

	base, err := url.Parse(appReleaseLatestURL)
	if err != nil {
		return appRelease{}, err
	}
	ref, err := url.Parse(location)
	if err != nil {
		return appRelease{}, err
	}
	target := base.ResolveReference(ref)
	tag := tagFromReleasePath(target.Path)
	if tag == "" {
		return appRelease{}, fmt.Errorf("无法从发布地址解析版本号: %s", target.String())
	}
	version := strings.TrimPrefix(tag, "v")
	if !dshVersionPattern.MatchString(version) {
		return appRelease{}, fmt.Errorf("发布版本号不合法: %s", tag)
	}
	return appRelease{Version: version, Tag: tag, URL: target.String()}, nil
}

// tagFromReleasePath extracts "v0.1.18" from ".../releases/tag/v0.1.18".
func tagFromReleasePath(path string) string {
	const marker = "/releases/tag/"
	i := strings.Index(path, marker)
	if i < 0 {
		return ""
	}
	tag := strings.Trim(path[i+len(marker):], "/")
	if tag == "" || strings.Contains(tag, "/") {
		return ""
	}
	return tag
}

// appSemver is the subset of semver this updater needs: three numeric fields
// plus optional prerelease identifiers.
type appSemver struct {
	core [3]int
	pre  []string
}

func parseAppSemver(v string) (appSemver, bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if v == "" {
		return appSemver{}, false
	}
	if i := strings.IndexByte(v, '+'); i >= 0 {
		v = v[:i]
	}
	var pre []string
	if i := strings.IndexByte(v, '-'); i >= 0 {
		pre = strings.Split(v[i+1:], ".")
		if len(pre) == 0 || pre[0] == "" {
			return appSemver{}, false
		}
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return appSemver{}, false
	}
	var s appSemver
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || strconv.Itoa(n) != p {
			return appSemver{}, false
		}
		s.core[i] = n
	}
	s.pre = pre
	return s, true
}

// compareAppVersions returns 1 when a is newer than b, -1 when older, 0 when
// equal. Unparseable inputs fall back to a lexical comparison.
func compareAppVersions(a, b string) int {
	av, okA := parseAppSemver(a)
	bv, okB := parseAppSemver(b)
	if !okA || !okB {
		return sign(strings.Compare(strings.TrimPrefix(a, "v"), strings.TrimPrefix(b, "v")))
	}
	for i := 0; i < 3; i++ {
		if av.core[i] != bv.core[i] {
			return sign(av.core[i] - bv.core[i])
		}
	}
	if len(av.pre) == 0 && len(bv.pre) == 0 {
		return 0
	}
	if len(av.pre) == 0 {
		return 1
	}
	if len(bv.pre) == 0 {
		return -1
	}
	for i := 0; i < len(av.pre) && i < len(bv.pre); i++ {
		x, y := av.pre[i], bv.pre[i]
		xn, xErr := strconv.Atoi(x)
		yn, yErr := strconv.Atoi(y)
		switch {
		case xErr == nil && yErr == nil:
			if xn != yn {
				return sign(xn - yn)
			}
		case xErr == nil:
			return -1
		case yErr == nil:
			return 1
		default:
			if x != y {
				return sign(strings.Compare(x, y))
			}
		}
	}
	switch {
	case len(av.pre) == len(bv.pre):
		return 0
	case len(av.pre) < len(bv.pre):
		return -1
	default:
		return 1
	}
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	default:
		return 0
	}
}

// appUpdateAssetName picks the release artifact for a platform. The names are
// pinned by .github/workflows/release.yml and the download page.
func appUpdateAssetName(goos string) string {
	switch goos {
	case "darwin":
		return "dsh-desktop-darwin-universal.zip"
	case "windows":
		return "dsh-desktop.exe"
	case "linux":
		return "dsh-desktop-linux-amd64.tar.gz"
	default:
		return ""
	}
}

// appUpdateAssetURL builds the GitHub release download URL for this platform.
func appUpdateAssetURL(rel appRelease) (string, error) {
	name := appUpdateAssetName(runtime.GOOS)
	if name == "" {
		return "", fmt.Errorf("当前平台 %s 暂不支持自动更新，请手动下载", runtime.GOOS)
	}
	tag := rel.Tag
	if tag == "" {
		tag = "v" + rel.Version
	}
	return appReleaseDownloadBase + "/" + tag + "/" + name, nil
}

// currentExecutablePath resolves the running binary (following symlinks).
func currentExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("无法定位当前可执行文件: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return exe, nil
}

// enclosingAppBundle walks up from the executable to the containing .app
// directory; it returns "" when the binary does not live in a bundle.
func enclosingAppBundle(exe string) string {
	dir := filepath.Dir(exe)
	for {
		if strings.HasSuffix(dir, ".app") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// ensureDirWritable probes the directory with a temporary file so the updater
// can fail before downloading when the install location is read-only.
func ensureDirWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".dsh-update-probe-*")
	if err != nil {
		return err
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return err
	}
	return os.Remove(name)
}

// resolveAppUpdateTarget decides what the helper must replace once the app
// quits, and validates the install location up front.
func resolveAppUpdateTarget() (appUpdateTarget, error) {
	exe, err := currentExecutablePath()
	if err != nil {
		return appUpdateTarget{}, err
	}
	switch runtime.GOOS {
	case "darwin":
		bundle := enclosingAppBundle(exe)
		if bundle == "" {
			return appUpdateTarget{}, errors.New("当前不是从 .app 运行，无法自动替换；请手动下载更新")
		}
		if strings.HasPrefix(bundle, "/Volumes/") {
			return appUpdateTarget{}, errors.New("应用正从 DMG 运行，请先拖入「应用程序」文件夹再自动更新")
		}
		if err := ensureDirWritable(filepath.Dir(bundle)); err != nil {
			return appUpdateTarget{}, fmt.Errorf("没有写入 %s 的权限: %w", filepath.Dir(bundle), err)
		}
		return appUpdateTarget{Path: bundle, IsBundle: true}, nil
	case "windows", "linux":
		if err := ensureDirWritable(filepath.Dir(exe)); err != nil {
			return appUpdateTarget{}, fmt.Errorf("没有写入 %s 的权限: %w", filepath.Dir(exe), err)
		}
		return appUpdateTarget{Path: exe}, nil
	default:
		return appUpdateTarget{}, fmt.Errorf("不支持自动更新的平台: %s", runtime.GOOS)
	}
}

// runAppUpdate is the background flow behind StartAppUpdate.
func (a *App) runAppUpdate() {
	defer func() {
		appUpdateRun.mu.Lock()
		appUpdateRun.running = false
		appUpdateRun.mu.Unlock()
	}()

	current := appVersion
	// The UI only calls StartAppUpdate after a successful CheckAppUpdate, so the
	// flow goes straight to downloading instead of re-emitting checking/available,
	// which would make the button flicker between states on click.
	rel, err := fetchLatestAppRelease()
	if err != nil {
		a.emitAppUpdateError(current, "", fmt.Errorf("检查更新失败: %w", err))
		return
	}
	if compareAppVersions(rel.Version, current) <= 0 {
		a.emitAppUpdate(appUpdateEvent{State: appUpdateLatest, Current: current, Latest: rel.Version, Message: "已是最新版本"})
		return
	}

	// Validate the install location before spending a download on it.
	target, err := resolveAppUpdateTarget()
	if err != nil {
		a.emitAppUpdateError(current, rel.Version, err)
		return
	}

	assetURL, err := appUpdateAssetURL(rel)
	if err != nil {
		a.emitAppUpdateError(current, rel.Version, err)
		return
	}

	workRoot := filepath.Join(stateDir(), appUpdateStageDir)
	if err := os.RemoveAll(workRoot); err != nil {
		a.emitAppUpdateError(current, rel.Version, fmt.Errorf("清理旧的更新缓存失败: %w", err))
		return
	}
	workDir := filepath.Join(workRoot, rel.Version)
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		a.emitAppUpdateError(current, rel.Version, fmt.Errorf("创建更新缓存目录失败: %w", err))
		return
	}
	downloadPath := filepath.Join(workDir, filepath.Base(assetURL))

	a.emitAppUpdate(appUpdateEvent{
		State:     appUpdateDownloading,
		Current:   current,
		Latest:    rel.Version,
		HasUpdate: true,
		Progress:  0,
		Message:   "正在下载 " + rel.Version + "…",
	})
	err = downloadAppUpdate(a.ctx, assetURL, downloadPath, func(pct int) {
		a.emitAppUpdate(appUpdateEvent{
			State:     appUpdateDownloading,
			Current:   current,
			Latest:    rel.Version,
			HasUpdate: true,
			Progress:  pct,
			Message:   fmt.Sprintf("正在下载 %s… %d%%", rel.Version, pct),
		})
	})
	if err != nil {
		a.emitAppUpdateError(current, rel.Version, fmt.Errorf("下载更新失败: %w", err))
		return
	}

	a.emitAppUpdate(appUpdateEvent{
		State:     appUpdateInstalling,
		Current:   current,
		Latest:    rel.Version,
		HasUpdate: true,
		Progress:  100,
		Message:   "正在安装更新…",
	})
	if err := installAppUpdate(rel, downloadPath, workDir, target); err != nil {
		a.emitAppUpdateError(current, rel.Version, err)
		return
	}

	a.emitAppUpdate(appUpdateEvent{
		State:     appUpdateRestarting,
		Current:   current,
		Latest:    rel.Version,
		HasUpdate: true,
		Progress:  100,
		Message:   "更新已安装，正在重启…",
	})
	time.Sleep(700 * time.Millisecond)
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
}

func (a *App) emitAppUpdate(ev appUpdateEvent) {
	a.emit(appUpdateEventName, ev)
}

func (a *App) emitAppUpdateError(current, latest string, err error) {
	a.emitAppUpdate(appUpdateEvent{
		State:   appUpdateError,
		Current: current,
		Latest:  latest,
		Message: "更新失败: " + err.Error(),
		Error:   err.Error(),
	})
}

// downloadAppUpdate streams the release asset to dest and reports integer
// percentages. Content-Length is checked so a truncated download cannot be
// installed.
func downloadAppUpdate(ctx context.Context, assetURL, dest string, onProgress func(int)) error {
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "dsh-desktop/"+appVersion)

	resp, err := appDownloadHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub 返回 %s", resp.Status)
	}

	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()

	total := resp.ContentLength
	buf := make([]byte, 64*1024)
	var written int64
	lastPct := -1
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := f.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
			written += int64(n)
			if total > 0 && onProgress != nil {
				pct := int(written * 100 / total)
				if pct > 100 {
					pct = 100
				}
				if pct != lastPct {
					lastPct = pct
					onProgress(pct)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if written == 0 {
		return errors.New("下载内容为空")
	}
	if total > 0 && written != total {
		return fmt.Errorf("下载不完整（%d/%d 字节）", written, total)
	}
	return nil
}

// installAppUpdate stages the download and launches the detached helper that
// swaps the app after this process exits.
func installAppUpdate(rel appRelease, downloadPath, workDir string, target appUpdateTarget) error {
	switch runtime.GOOS {
	case "darwin":
		return installAppUpdateDarwin(rel, downloadPath, workDir, target)
	case "windows":
		return installAppUpdateWindows(rel, downloadPath, workDir, target)
	case "linux":
		return installAppUpdateLinux(rel, downloadPath, workDir, target)
	default:
		return fmt.Errorf("不支持自动更新的平台: %s", runtime.GOOS)
	}
}

func installAppUpdateDarwin(rel appRelease, zipPath, workDir string, target appUpdateTarget) error {
	_ = rel
	if !target.IsBundle {
		return errors.New("自动更新需要 .app 安装环境")
	}
	ditto, err := exec.LookPath("ditto")
	if err != nil {
		return fmt.Errorf("系统缺少 ditto 命令: %w", err)
	}
	extractDir := filepath.Join(workDir, "extracted")
	if err := os.RemoveAll(extractDir); err != nil {
		return err
	}
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return err
	}
	if out, err := runUpdateCommand(ditto, "-x", "-k", zipPath, extractDir); err != nil {
		return fmt.Errorf("解压更新包失败: %w (%s)", err, out)
	}
	staged := findStagedAppBundle(extractDir)
	if staged == "" {
		return errors.New("更新包内未找到 dsh-desktop.app")
	}
	codesign, _ := exec.LookPath("codesign")
	if codesign == "" {
		codesign = "/usr/bin/codesign"
	}
	if out, err := runUpdateCommand(codesign, "--verify", "--deep", "--strict", staged); err != nil {
		return fmt.Errorf("更新包签名校验失败，已取消更新: %w (%s)", err, out)
	}
	script := darwinBundleUpdateScript(os.Getpid(), target.Path, staged, workDir, updateLogPath())
	helperPath := filepath.Join(workDir, "apply-update.sh")
	if err := os.WriteFile(helperPath, []byte(script), 0o700); err != nil {
		return err
	}
	return launchUpdateHelper("/bin/sh", helperPath)
}

func installAppUpdateLinux(rel appRelease, archivePath, workDir string, target appUpdateTarget) error {
	_ = rel
	if target.IsBundle {
		return errors.New("Linux 平台不支持 .app 替换")
	}
	tarBin, err := exec.LookPath("tar")
	if err != nil {
		return fmt.Errorf("系统缺少 tar 命令: %w", err)
	}
	extractDir := filepath.Join(workDir, "extracted")
	if err := os.RemoveAll(extractDir); err != nil {
		return err
	}
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return err
	}
	if out, err := runUpdateCommand(tarBin, "-xzf", archivePath, "-C", extractDir); err != nil {
		return fmt.Errorf("解压更新包失败: %w (%s)", err, out)
	}
	staged := findFileNamed(extractDir, "dsh-desktop")
	if staged == "" {
		return errors.New("更新包内未找到 dsh-desktop 可执行文件")
	}
	if err := os.Chmod(staged, 0o755); err != nil {
		return err
	}
	script := linuxBinaryUpdateScript(os.Getpid(), target.Path, staged, workDir, updateLogPath())
	helperPath := filepath.Join(workDir, "apply-update.sh")
	if err := os.WriteFile(helperPath, []byte(script), 0o700); err != nil {
		return err
	}
	return launchUpdateHelper("/bin/sh", helperPath)
}

func installAppUpdateWindows(rel appRelease, exePath, workDir string, target appUpdateTarget) error {
	_ = rel
	if target.IsBundle {
		return errors.New("Windows 平台不支持 .app 替换")
	}
	staged, err := filepath.Abs(exePath)
	if err != nil {
		return err
	}
	script := windowsBinaryUpdateScript(os.Getpid(), target.Path, staged, workDir, updateLogPath())
	helperPath := filepath.Join(workDir, "apply-update.cmd")
	if err := os.WriteFile(helperPath, []byte(script), 0o600); err != nil {
		return err
	}
	return launchUpdateHelper("cmd", "/c", helperPath)
}

// findStagedAppBundle returns the first *.app directory under dir, preferring
// the expected bundle name.
func findStagedAppBundle(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	fallback := ""
	for _, e := range entries {
		if !e.IsDir() || !strings.HasSuffix(e.Name(), ".app") {
			continue
		}
		if e.Name() == "dsh-desktop.app" {
			return filepath.Join(dir, e.Name())
		}
		if fallback == "" {
			fallback = filepath.Join(dir, e.Name())
		}
	}
	return fallback
}

// findFileNamed walks dir for a regular file named name.
func findFileNamed(dir, name string) string {
	var found string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type().IsRegular() && d.Name() == name {
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func updateLogPath() string {
	return filepath.Join(stateDir(), "logs", "update.log")
}

// runUpdateCommand runs a system helper and folds stderr into the returned
// message.
func runUpdateCommand(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// launchUpdateHelper starts the detached installer script. The script waits for
// this process to exit, swaps the app and relaunches it.
func launchUpdateHelper(program string, args ...string) error {
	cmd := exec.Command(program, args...)
	configureUpdateHelper(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动更新辅助进程失败: %w", err)
	}
	return cmd.Process.Release()
}

// shQuote single-quotes a path for /bin/sh.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// darwinBundleUpdateScript builds the detached installer that replaces the .app
// bundle after the app exits. It rolls back to the previous bundle when the
// copy fails.
func darwinBundleUpdateScript(pid int, bundle, stagedBundle, workDir, logPath string) string {
	return fmt.Sprintf(`#!/bin/sh
# dsh-desktop auto-update helper (generated)
set -u
PID=%d
TARGET=%s
STAGED=%s
WORK=%s
LOG=%s
mkdir -p "$(dirname "$LOG")" 2>/dev/null || true
exec >>"$LOG" 2>&1
echo "[$(date '+%%Y-%%m-%%d %%H:%%M:%%S')] applying dsh-desktop update (pid=$PID)"
i=0
while kill -0 "$PID" 2>/dev/null; do
    i=$((i + 1))
    if [ "$i" -ge 600 ]; then
        echo "timed out waiting for pid $PID"
        exit 1
    fi
    sleep 0.2
done
BACKUP="$TARGET.update-old"
rm -rf "$BACKUP"
if [ -e "$TARGET" ] && ! mv "$TARGET" "$BACKUP"; then
    echo "could not move the current app aside"
    open "$TARGET" 2>/dev/null || true
    exit 1
fi
if ! ditto "$STAGED" "$TARGET"; then
    echo "copy failed; restoring the previous version"
    rm -rf "$TARGET"
    if [ -e "$BACKUP" ]; then
        mv "$BACKUP" "$TARGET"
    fi
    open "$TARGET" 2>/dev/null || true
    exit 1
fi
xattr -dr com.apple.quarantine "$TARGET" 2>/dev/null || true
rm -rf "$BACKUP"
echo "launching the updated app"
open -n "$TARGET"
rm -rf "$WORK"
`, pid, shQuote(bundle), shQuote(stagedBundle), shQuote(workDir), shQuote(logPath))
}

// linuxBinaryUpdateScript replaces the running binary via rename, which keeps
// working while the old inode is still mapped, then relaunches it.
func linuxBinaryUpdateScript(pid int, binary, stagedBinary, workDir, logPath string) string {
	return fmt.Sprintf(`#!/bin/sh
# dsh-desktop auto-update helper (generated)
set -u
PID=%d
TARGET=%s
STAGED=%s
WORK=%s
LOG=%s
mkdir -p "$(dirname "$LOG")" 2>/dev/null || true
exec >>"$LOG" 2>&1
echo "[$(date '+%%Y-%%m-%%d %%H:%%M:%%S')] applying dsh-desktop update (pid=$PID)"
i=0
while kill -0 "$PID" 2>/dev/null; do
    i=$((i + 1))
    if [ "$i" -ge 600 ]; then
        echo "timed out waiting for pid $PID"
        exit 1
    fi
    sleep 0.2
done
cp "$STAGED" "$TARGET.update-new" || exit 1
chmod 755 "$TARGET.update-new" || exit 1
mv -f "$TARGET.update-new" "$TARGET" || exit 1
nohup "$TARGET" >/dev/null 2>&1 &
rm -rf "$WORK"
`, pid, shQuote(binary), shQuote(stagedBinary), shQuote(workDir), shQuote(logPath))
}

// windowsBinaryUpdateScript replaces the portable exe after the app exits.
func windowsBinaryUpdateScript(pid int, exe, stagedExe, workDir, logPath string) string {
	template := `@echo off
setlocal
set "PID=%d"
set "TARGET=%s"
set "STAGED=%s"
set "WORK=%s"
set "LOG=%s"
set /a TRIES=0
:wait
tasklist /FI "PID eq %%PID%%" 2>nul | find "%%PID%%" >nul
if not errorlevel 1 (
    set /a TRIES+=1
    if %%TRIES%% GEQ 600 (
        exit /b 1
    )
    timeout /t 1 /nobreak >nul
    goto wait
)
move /Y "%%STAGED%%" "%%TARGET%%" >nul
if errorlevel 1 (
    start "" "%%TARGET%%"
    exit /b 1
)
start "" "%%TARGET%%"
rmdir /s /q "%%WORK%%" >nul 2>&1
(goto) 2>nul & del "%%~f0"
`
	script := fmt.Sprintf(template, pid, exe, stagedExe, workDir, logPath)
	return strings.ReplaceAll(script, "\n", "\r\n")
}
