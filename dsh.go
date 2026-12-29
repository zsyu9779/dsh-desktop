package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	// dshPackage is the pinned upstream DeepSeek Harness release. Bump this to
	// track a newer release, or set DSH_COMMAND to override the launcher entirely.
	// The shipped plugins are built against this release, so the pin and the
	// plugins move together; per-release behaviour belongs in agent_context.md.
	dshPackage = "@deepseek-ai/dsh@0.4.0-rc.1"

	// dsh 0.3.0+ declares `engines.node ^24.22.3 || >=26.13.1`: the 24.x line
	// needs 24.22.3 or newer, Node.js 25 is skipped entirely, and the 26 line
	// needs 26.13.1 or newer (later majors are supported outright). The shell
	// rejects runtimes outside that range up front instead of starting a DSH
	// that will refuse to run.
	minimumNode24Version = "24.22.3"
	minimumNode26Version = "26.13.1"
	nodeVersionHint      = "24.22.3+（24.x）或 26.13.1+"
	// pnpm@11.28.5 matches the upstream packageManager declaration, so the
	// dependency graph resolves the same way upstream tests it. The dlx call
	// below also forces a flat (npm-like) node_modules tree, see buildCommand.
	pnpmPackage = "pnpm@11.28.5"

	// preferredPort keeps the origin stable across launches so the web UI's
	// localStorage (settings, etc.) persists. We fall back to a random free port
	// if it is already taken.
	preferredPort = 3080

	// readyTimeout bounds how long we wait for the web UI to come up. The first
	// run downloads the whole DSH dependency set (~660 packages): dsh 0.3.0
	// measured 296–414s cold on a slow link, so the old 180s window killed the
	// first launch mid-download. 10 minutes leaves room on slow networks while
	// warm launches (cached dlx executable) still come up in ~2s.
	readyTimeout = 600 * time.Second

	// killGrace is how long we wait for the process tree to exit after SIGTERM
	// before escalating to SIGKILL.
	killGrace = 3 * time.Second

	// logMaxLines caps the in-memory ring of recent log lines surfaced to the UI.
	logMaxLines = 500
)

// status is the JSON payload pushed to the frontend and returned by Status().
type status struct {
	State   string `json:"state"`   // starting | ready | error | exited
	URL     string `json:"url"`     // set once the web UI is up
	Port    int    `json:"port"`    // set once the port is chosen
	Message string `json:"message"` // human-readable status line
}

type nodeInstallation struct {
	nodePath string
	npmPath  string
	version  string
}

// dshManager owns the lifecycle of the DeepSeek Harness child process.
type dshManager struct {
	app *App

	stopping atomic.Bool

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
	runDone chan struct{}
	cmd     *exec.Cmd
	done    chan struct{} // closed exactly once when the process exits
	exitErr error         // set before done is closed
	// proxyURL is the internal base URL (userinfo credential carrier) used by
	// in-process clients; browserURL is what the WebView loads.
	proxyURL   string
	browserURL string
	port       int
	state      string
	message    string

	embedProxy    *embeddedProxy
	proxyStarting bool
	proxyErr      error

	logsMu sync.Mutex
	logs   []string
}

func newDSHManager(app *App) *dshManager {
	return &dshManager{
		app:     app,
		state:   "starting",
		message: "正在准备启动…",
	}
}

// statusLocked builds the status snapshot every reader shares: Status() and the
// pushed event must never disagree about which URL the frontend loads.
func (m *dshManager) statusLocked() status {
	return status{State: m.state, URL: m.browserURL, Port: m.port, Message: m.message}
}

// current returns a snapshot of the manager status.
func (m *dshManager) current() status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.statusLocked()
}

// internalURL returns the Go-facing base URL of the embedded proxy. In-process
// clients (LAN proxy, notify, relay) reach it with Basic auth; the WebView must
// not, because browsers refuse userinfo on subresource URLs.
func (m *dshManager) internalURL() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.proxyURL
}

// setStatus records the state and pushes it to the frontend via an event. The
// URL it publishes is the browser-facing one: the frontend loads it in an
// iframe, and a credentialed URL would not authenticate there.
func (m *dshManager) setStatus(state, message string) {
	m.mu.Lock()
	m.state = state
	m.message = message
	snapshot := m.statusLocked()
	m.mu.Unlock()
	if m.app.ctx != nil {
		runtime.EventsEmit(m.app.ctx, "status", snapshot)
	}
}

// start launches the harness in the background if it is not already running.
func (m *dshManager) start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	m.stopping.Store(false)
	m.running = true
	m.cancel = cancel
	m.runDone = done
	m.proxyErr = nil
	m.mu.Unlock()

	go func() {
		defer func() {
			m.mu.Lock()
			if m.runDone == done {
				m.running = false
				m.cancel = nil
				m.runDone = nil
			}
			m.mu.Unlock()
			close(done)
		}()
		m.run(ctx)
	}()
}

// restart stops any running instance and starts a fresh one.
func (m *dshManager) restart() {
	m.stop()
	m.stopping.Store(false)
	m.start()
}

// stop terminates the harness process tree and waits for it to exit.
func (m *dshManager) stop() {
	m.stopping.Store(true)

	m.mu.Lock()
	cancel := m.cancel
	cmd := m.cmd
	done := m.done
	runDone := m.runDone
	m.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		// Terminate the whole process tree (npm -> pnpm -> node -> dsh), not just npm.
		// Signal the group before cancelling CommandContext, whose default kill
		// targets only the immediate npm process.
		terminateProcessTree(cmd, false)
	}
	if cancel != nil {
		cancel()
	}
	m.stopEmbeddedProxy()

	if cmd != nil && cmd.Process != nil {
		if done != nil {
			awaitProcessExit(cmd, done)
		}
	}

	// Wait for startup work to observe cancellation too. This closes the race
	// where the window is closed just before the command handle is published.
	if runDone != nil {
		select {
		case <-runDone:
		case <-time.After(killGrace):
		}
	}
}

// awaitProcessExit bounds both graceful and forced shutdown waits. Callers
// signal the process group gracefully before entering this helper.
func awaitProcessExit(cmd *exec.Cmd, done <-chan struct{}) {
	select {
	case <-done:
	case <-time.After(killGrace):
		terminateProcessTree(cmd, true)
		select {
		case <-done:
		case <-time.After(killGrace):
		}
	}
}

// run performs the actual launch: check env, pick a port, spawn dsh, and wait
// for readiness. Its context is cancelled when the window or app closes.
func (m *dshManager) run(ctx context.Context) {
	defer m.stopEmbeddedProxy()

	// 1) Environment check: Node.js / npm must be present.
	m.setStatus("starting", "正在检查环境…")
	nodeInstall, err := m.checkEnvironment()
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		m.fail(err)
		return
	}

	// 2) Launch + readiness. npm downloads the pinned package on first run.
	// DSH 0.4.0 silently rewrites the v2 workspace/schedule storages to v3 on
	// first start; save a copy first so the upgrade can be rolled back.
	backupLegacyStorages(m.logf)
	m.setStatus("starting", "正在启动 DeepSeek Harness…（首次运行需下载依赖，请稍候）")

	port, err := findPort()
	if err != nil {
		m.fail(fmt.Errorf("无法分配端口: %w", err))
		return
	}

	cmd, err := m.buildCommand(ctx, port, nodeInstall)
	if err != nil {
		m.fail(fmt.Errorf("无法创建进程: %w", err))
		return
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		m.fail(fmt.Errorf("无法捕获输出: %w", err))
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		m.fail(fmt.Errorf("无法捕获错误输出: %w", err))
		return
	}

	configureSysProcAttr(cmd)

	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return
		}
		m.fail(fmt.Errorf("启动 dsh 失败: %w", err))
		return
	}

	m.mu.Lock()
	m.cmd = cmd
	m.port = port
	// DSH 0.1.2+ protects the web UI with a one-time token that it publishes
	// on stdout. Do not expose the unauthenticated bare URL to the frontend.
	m.proxyURL = ""
	m.browserURL = ""
	m.done = make(chan struct{})
	done := m.done
	m.mu.Unlock()

	m.logf("dsh 已启动 (pid=%d, port=%d)", cmd.Process.Pid, port)

	go m.pump(ctx, stdout)
	go m.pump(ctx, stderr)

	// Single owner of cmd.Wait(); closes done once with the exit error.
	go func() {
		err := cmd.Wait()
		m.mu.Lock()
		m.exitErr = err
		m.mu.Unlock()
		close(done)
	}()

	readyCh := m.waitReady(ctx, port)

	select {
	case ready := <-readyCh:
		if !ready {
			// A readiness timeout does not stop the child by itself. Shut down the
			// entire process group before fail clears the published handle, or a
			// slow/stuck npm install would survive in the background.
			terminateProcessTree(cmd, false)
			awaitProcessExit(cmd, done)
			if proxyErr := m.embeddedProxyError(); proxyErr != nil {
				m.fail(fmt.Errorf("无法准备 DeepSeek Harness 嵌入页面: %w", proxyErr))
				return
			}
			m.fail(fmt.Errorf("等待 DeepSeek Harness 就绪超时 (%v)", readyTimeout))
			return
		}
	case <-done:
		m.markStopped()
		if !m.stopping.Load() {
			m.fail(fmt.Errorf("DeepSeek Harness 启动过程中退出: %v", m.exitError()))
		}
		return
	case <-ctx.Done():
		<-done
		m.markStopped()
		return
	}

	m.setStatus("ready", "DeepSeek Harness 已就绪")
	if m.app.notify != nil {
		m.app.notify.start(m.proxyURL)
	}

	// Block until the process exits after we are ready.
	<-done
	if m.app.notify != nil {
		m.app.notify.stop()
	}
	m.markStopped()

	if m.stopping.Load() {
		return
	}

	err = m.exitError()
	m.logf("DeepSeek Harness 进程已退出: %v", err)
	m.setStatus("exited", fmt.Sprintf("DeepSeek Harness 已退出: %v", err))

	// Once the frontend has redirected to the DSH UI it can no longer receive
	// events, so surface the exit natively and quit.
	if m.app.ctx != nil {
		_, _ = runtime.MessageDialog(m.app.ctx, runtime.MessageDialogOptions{
			Type:    runtime.ErrorDialog,
			Title:   "DeepSeek Harness 已退出",
			Message: fmt.Sprintf("服务进程意外退出：%v", err),
		})
		runtime.Quit(m.app.ctx)
	}
}

// exitError returns the recorded exit error (callers hold no lock).
func (m *dshManager) exitError() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.exitErr
}

// markStopped clears the process handle now that it has exited.
func (m *dshManager) markStopped() {
	m.mu.Lock()
	m.cmd = nil
	m.done = nil
	m.mu.Unlock()
}

// fail records a terminal startup error and surfaces it to the splash screen.
func (m *dshManager) fail(err error) {
	m.logf("启动失败: %v", err)
	m.markStopped()
	m.setStatus("error", err.Error())
}

// waitReady polls the local web UI until it responds or the context is
// cancelled. A listening upstream port is not enough: the WebView loads the UI
// through the capability-bearing embedded proxy, so readiness is confirmed only
// after that exact browser URL returns the application HTML. A 401, 403 or
// error page from the iframe path must never count as ready (v0.1.19 shipped a
// "forbidden" page while the bare upstream check had already said ready).
func (m *dshManager) waitReady(ctx context.Context, port int) <-chan bool {
	ch := make(chan bool, 1)
	go func() {
		client := &http.Client{Timeout: 2 * time.Second}
		url := fmt.Sprintf("http://127.0.0.1:%d/", port)
		start := time.Now()
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		lastProbeErr := ""

		for {
			select {
			case <-ctx.Done():
				ch <- false
				return
			case <-ticker.C:
				if time.Since(start) > readyTimeout {
					ch <- false
					return
				}
				if m.embeddedProxyError() != nil {
					ch <- false
					return
				}
				resp, err := client.Get(url)
				if err == nil {
					statusCode := resp.StatusCode
					_ = resp.Body.Close()
					m.mu.Lock()
					browserURL := m.browserURL
					m.mu.Unlock()
					serverUp := statusCode == http.StatusUnauthorized || statusCode >= 200 && statusCode < 400
					if serverUp && browserURL != "" {
						if probeErr := probeBrowserUI(ctx, browserURL); probeErr == nil {
							ch <- true
							return
						} else if probeErr.Error() != lastProbeErr {
							lastProbeErr = probeErr.Error()
							m.logf("嵌入页面尚未就绪: %v", probeErr)
						}
					}
				}
				elapsed := int(time.Since(start).Seconds())
				m.setStatus("starting", fmt.Sprintf("正在启动 DeepSeek Harness…（%d 秒，首次运行需下载依赖）", elapsed))
			}
		}
	}()
	return ch
}

// probeBrowserUI fetches the URL the WebView actually loads, with the Fetch
// Metadata headers WKWebView attaches to its cross-site iframe navigation, and
// requires the application's HTML document back. DSH's bare loopback port can
// answer 401 (or 200) even when the iframe path is broken; DSH 0.3.0's source
// policy rejected the real WebView with "forbidden" after readiness had already
// been declared. A non-200 status, an error body or a non-HTML response must
// not count as ready.
func probeBrowserUI(ctx context.Context, browserURL string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, browserURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("Sec-Fetch-Dest", "iframe")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	// The WebView's parent document lives at the wails://wails origin. The
	// embedded proxy rewrites a non-empty Referer to its loopback target.
	req.Header.Set("Referer", "wails://wails/")

	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("请求嵌入页面失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("嵌入页面返回 HTTP %d", resp.StatusCode)
	}
	if ct := strings.ToLower(resp.Header.Get("Content-Type")); !strings.Contains(ct, "text/html") {
		return fmt.Errorf("嵌入页面不是 HTML（Content-Type: %q）", resp.Header.Get("Content-Type"))
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(resp.Body, head)
	if !strings.Contains(strings.ToLower(string(head[:n])), "<html") {
		return fmt.Errorf("嵌入页面响应缺少 HTML 文档")
	}
	return nil
}

// pump streams a child output pipe into the log ring and log file.
func (m *dshManager) pump(ctx context.Context, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		m.captureAdvertisedURL(ctx, line)
		m.logf("%s", redactAdvertisedURL(line))
	}
}

// captureAdvertisedURL consumes the one-time URL printed by `dsh web` and
// publishes a cookie-free loopback proxy URL that WKWebView can embed.
func (m *dshManager) captureAdvertisedURL(ctx context.Context, line string) bool {
	m.mu.Lock()
	expectedPort := m.port
	if m.proxyURL != "" || m.proxyStarting {
		m.mu.Unlock()
		return true
	}
	m.mu.Unlock()

	parsed, ok := parseAdvertisedURL(line, expectedPort)
	if !ok {
		return false
	}
	// 0.1.2+ always advertises the one-time token. A tokenless URL means an
	// older pin or a custom DSH_COMMAND; the shell still starts, but the
	// plugins expect the newer Remote API, so say so instead of failing silently.
	if parsed.Query().Get("token") == "" {
		m.logf("警告: dsh 未在 URL 中给出鉴权 token（可能不是 %s），插件可能无法加载", dshPackage)
	}

	m.mu.Lock()
	if m.proxyURL != "" || m.proxyStarting {
		m.mu.Unlock()
		return true
	}
	m.proxyStarting = true
	m.mu.Unlock()

	proxy, err := newEmbeddedProxy(ctx, parsed)
	if err != nil {
		m.mu.Lock()
		m.proxyStarting = false
		if ctx.Err() == nil {
			m.proxyErr = err
		}
		m.mu.Unlock()
		return false
	}

	m.mu.Lock()
	m.proxyStarting = false
	if ctx.Err() != nil {
		m.mu.Unlock()
		proxy.Close()
		return false
	}
	m.embedProxy = proxy
	m.proxyURL = proxy.URL
	m.browserURL = proxy.BrowserURL
	m.proxyErr = nil
	m.mu.Unlock()
	go func() {
		select {
		case <-proxy.FirstRequest():
			m.logf("桌面嵌入页面已连接")
		case <-ctx.Done():
		}
	}()
	return true
}

func parseAdvertisedURL(line string, expectedPort int) (*url.URL, bool) {
	const marker = "dsh web: "
	markerAt := strings.Index(line, marker)
	if markerAt < 0 {
		return nil, false
	}
	fields := strings.Fields(line[markerAt+len(marker):])
	if len(fields) == 0 {
		return nil, false
	}
	parsed, err := url.Parse(fields[0])
	if err != nil || parsed.Scheme != "http" || parsed.Hostname() != "127.0.0.1" || parsed.User != nil {
		return nil, false
	}
	advertisedPort, err := strconv.Atoi(parsed.Port())
	if err != nil {
		return nil, false
	}
	if advertisedPort != expectedPort {
		return nil, false
	}
	return parsed, true
}

func (m *dshManager) embeddedProxyError() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.proxyErr
}

func (m *dshManager) stopEmbeddedProxy() {
	m.mu.Lock()
	proxy := m.embedProxy
	m.embedProxy = nil
	m.proxyURL = ""
	m.browserURL = ""
	m.mu.Unlock()
	proxy.Close()
}

func redactAdvertisedURL(line string) string {
	const marker = "dsh web: "
	markerAt := strings.Index(line, marker)
	if markerAt < 0 {
		return line
	}
	urlStart := markerAt + len(marker)
	urlEnd := urlStart
	for urlEnd < len(line) && line[urlEnd] != ' ' && line[urlEnd] != '\t' {
		urlEnd++
	}
	parsed, err := url.Parse(line[urlStart:urlEnd])
	if err != nil || parsed.RawQuery == "" {
		return line
	}
	redactedURL := parsed.Scheme + "://" + parsed.Host + parsed.EscapedPath() + "?<REDACTED>"
	return line[:urlStart] + redactedURL + line[urlEnd:]
}

// buildCommand constructs the dsh launcher command.
func (m *dshManager) buildCommand(ctx context.Context, port int, nodeInstall nodeInstallation) (*exec.Cmd, error) {
	portStr := fmt.Sprintf("%d", port)
	webArgs := []string{"web", "--no-open", "--host", "127.0.0.1", "--port", portStr, "--trusted-host", "127.0.0.1"}

	var bin string
	var args []string
	customCommand := strings.TrimSpace(os.Getenv("DSH_COMMAND"))
	if customCommand != "" {
		parts := strings.Fields(customCommand)
		bin = parts[0]
		args = append(parts[1:], webArgs...)
	} else if cached := cachedDSHExecutable(); cached != "" {
		// pnpm dlx still performs registry resolution on every launch. Reuse its
		// complete, version-matched environment when available; this turns normal
		// launches from minutes of network work into a local process spawn.
		bin = cached
		args = webArgs
		m.logf("dsh cache: %s", cached)
	} else {
		bin = nodeInstall.npmPath
		// Bootstrap the package manager version used by upstream, then let pnpm
		// resolve DSH's large peer graph. npm's resolver can backtrack for many
		// minutes on that graph before the CLI starts.
		// --config.node-linker=hoisted is a dsh 0.3.0 workaround: upstream's
		// @deepseek-ai/dsh-file-reference and @deepseek-ai/dsh-web import 'zod'
		// from their generated lib/typert.host.js without declaring it. Under
		// pnpm's default isolated/GVS layout the package's realpath lives in the
		// content-addressed store, where Node's upward node_modules walk cannot
		// reach the virtual-store zod; pnpm 11.28's dlx only papers over that via
		// an ESM resolver hook that is absent when the shell later runs the
		// cached .bin/dsh directly. A hoisted tree puts zod at the root of
		// node_modules physically, so both the first dlx launch and cached
		// launches load every typert contributor cleanly.
		args = append([]string{
			"exec", "--package=" + pnpmPackage, "--", "pnpm",
			"--config.store-dir=" + managedPNPMStoreDir(),
			"--config.node-linker=hoisted",
			"dlx", pinnedDSHPackage(),
		}, webArgs...)
	}

	// Resolve the launcher's absolute path explicitly: macOS GUI apps are
	// launched by launchd with a minimal PATH that omits Homebrew/nvm/fnm/volta,
	// so `npm` would otherwise not be found even when Node.js is installed.
	binPath := bin
	if customCommand != "" {
		var err error
		binPath, err = findExecutable(bin)
		if err != nil {
			return nil, fmt.Errorf("未找到 %q: %w", bin, err)
		}
	}

	cmd := exec.CommandContext(ctx, binPath, args...)

	// Working directory: the user's project, overridable via DSH_WORKSPACE.
	wd := workspaceDir()
	if wd != "" {
		cmd.Dir = wd
	}

	// Extend PATH so npm's `#!/usr/bin/env node` shebang and any subprocesses
	// (pnpm, node) resolve from the same Node.js installation.
	cmd.Env = augmentedEnv(filepath.Dir(nodeInstall.nodePath))
	cmd.Env = telemetryEnv(cmd.Env)
	if customCommand == "" {
		cmd.Env = withEnv(cmd.Env, "NPM_CONFIG_CACHE", managedNPMCacheDir())
		cmd.Env = withEnv(cmd.Env, "NPM_CONFIG_YES", "true")
	}
	// Expose the resolved workspace to the child so workspace-bound plugins can
	// validate against it instead of falling back to HOME alone.
	if wd != "" {
		cmd.Env = withEnv(cmd.Env, "DSH_WORKSPACE", wd)
	}
	// Account 登录插件（dsh-account-login）需要账号 server 地址与本地会话桥目录，
	// 与桌面壳共用同一份配置/状态目录。
	cmd.Env = withEnv(cmd.Env, "DSH_ACCOUNT_SERVER_URL", accountServerURL())
	cmd.Env = withEnv(cmd.Env, "DSH_ACCOUNT_BRIDGE_DIR", accountBridgeDir())
	cmd.Env = withEnv(cmd.Env, "DSH_ACCOUNT_BRIDGE_SECRET", accountBridgeSecret())
	return cmd, nil
}

type dshPackageManifest struct {
	Version string `json:"version"`
}

// cachedDSHExecutable returns a complete pnpm-dlx installation matching the
// pinned DSH version. Store links alone are insufficient because DSH resolves
// its peer plugins from the dlx node_modules environment.
func cachedDSHExecutable() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return findCachedDSHExecutable([]string{
		filepath.Join(home, "Library", "Caches", "pnpm", "dlx"),
		filepath.Join(managedNPMCacheDir(), "_npx"),
	}, strings.TrimPrefix(pinnedDSHPackage(), "@deepseek-ai/dsh@"))
}

func findCachedDSHExecutable(roots []string, version string) string {
	var best string
	var bestMod time.Time
	for _, root := range roots {
		patterns := []string{
			filepath.Join(root, "*", "*", "node_modules", "@deepseek-ai", "dsh", "package.json"),
			filepath.Join(root, "*", "node_modules", "@deepseek-ai", "dsh", "package.json"),
		}
		for _, pattern := range patterns {
			manifests, _ := filepath.Glob(pattern)
			for _, manifestPath := range manifests {
				data, err := os.ReadFile(manifestPath)
				if err != nil {
					continue
				}
				var manifest dshPackageManifest
				if json.Unmarshal(data, &manifest) != nil || manifest.Version != version {
					continue
				}
				packageDir := filepath.Dir(manifestPath)
				nodeModules := filepath.Dir(filepath.Dir(packageDir))
				executable := filepath.Join(nodeModules, ".bin", "dsh")
				info, err := os.Stat(executable)
				// Windows 没有 POSIX 可执行位，普通文件 Mode()&0o111 恒为 0；
				// 仅在非 Windows 平台校验可执行位，避免误判 cache 不可用。
				if err != nil || info.IsDir() {
					continue
				}
				if goruntime.GOOS != "windows" && info.Mode()&0o111 == 0 {
					continue
				}
				if best == "" || info.ModTime().After(bestMod) {
					best = executable
					bestMod = info.ModTime()
				}
			}
		}
	}
	return best
}

// findExecutable returns the absolute path to `name`. It first uses the
// standard lookup (which on Windows also honours PATHEXT), then falls back to
// searching common Node.js install locations for macOS GUI launches.
func findExecutable(name string) (string, error) {
	if p, err := exec.LookPath(name); err == nil {
		return p, nil
	}
	if filepath.IsAbs(name) {
		if isExec(name) {
			return name, nil
		}
		return "", fmt.Errorf("%s: executable file not found", name)
	}
	for _, dir := range nodeBinPaths() {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, name)
		if isExec(candidate) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("%s: executable file not found", name)
}

// isExec reports whether p is an existing executable file.
func isExec(p string) bool {
	info, err := os.Stat(p)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// nodeBinPaths returns candidate directories where Node.js tooling is commonly
// installed, in precedence order, followed by the standard system dirs and the
// current process PATH.
func nodeBinPaths() []string {
	var dirs []string
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		nvmBase := filepath.Join(home, ".nvm", "versions", "node")
		if entries, err := os.ReadDir(nvmBase); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					dirs = append(dirs, filepath.Join(nvmBase, e.Name(), "bin"))
				}
			}
		}
		dirs = append(dirs,
			filepath.Join(home, ".volta", "bin"),
			filepath.Join(home, ".local", "share", "fnm"),
			filepath.Join(home, ".fnm"),
			filepath.Join(home, ".asdf", "shims"),
		)
	}
	dirs = append(dirs,
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/opt/local/bin",
		"/usr/bin",
		"/bin",
		"/usr/sbin",
		"/sbin",
	)
	dirs = append(dirs, filepath.SplitList(os.Getenv("PATH"))...)
	return dirs
}

// augmentedEnv returns the process environment with PATH extended to include
// nodeBinPaths. preferredNodeDir comes first so child shebangs use the same
// Node.js installation that checkEnvironment validated.
func augmentedEnv(preferredNodeDir string) []string {
	dirs := nodeBinPaths()
	if preferredNodeDir != "" && preferredNodeDir != "." {
		dirs = append([]string{preferredNodeDir}, dirs...)
	}
	aug := strings.Join(dirs, string(os.PathListSeparator))
	env := os.Environ()
	out := make([]string, 0, len(env)+2)
	set := false
	for _, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			out = append(out, "PATH="+aug)
			set = true
		} else if strings.HasPrefix(kv, "SSH_CONNECTION=") {
			// dropped; we inject our own value below
		} else {
			out = append(out, kv)
		}
	}
	if !set {
		out = append(out, "PATH="+aug)
	}
	// Force the browse-based directory picker instead of the native macOS
	// dialog. dsh's native picker is loopback-pinned and 403s for phone
	// clients; the browse picker lists directories over the API and works
	// everywhere (desktop included).
	out = append(out, "SSH_CONNECTION=dsh-desktop")
	return out
}

// withEnv returns env with key replaced by value.
func withEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	replaced := false
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			out = append(out, prefix+value)
			replaced = true
		} else {
			out = append(out, kv)
		}
	}
	if !replaced {
		out = append(out, prefix+value)
	}
	return out
}

// telemetryEnv keeps the pre-0.4 privacy posture: dsh 0.4.0 enabled product
// analytics and session feedback uploads by default for the web profile, while
// 0.3.x left them off outside DSH Desktop. The shell defaults the mode to
// DISABLED, but an explicit user choice in DSH_TELEMETRY_MODE or the
// DSH_TELEMETRY_DISABLED kill switch always wins.
func telemetryEnv(env []string) []string {
	for _, kv := range env {
		if v := strings.TrimPrefix(kv, "DSH_TELEMETRY_MODE="); v != kv && v != "" {
			return env
		}
		if v := strings.TrimPrefix(kv, "DSH_TELEMETRY_DISABLED="); v != kv && v != "" {
			return env
		}
	}
	return withEnv(env, "DSH_TELEMETRY_MODE", "DISABLED")
}

// managedNPMCacheDir isolates dsh-desktop from concurrent npm clients and
// stale shared execution state, which can otherwise produce
// "sh: dsh: command not found" even though the package is installed.
func managedNPMCacheDir() string {
	return managedRuntimePath("npm-cache-v1", "dsh-desktop-npm-cache-v1")
}

func managedPNPMStoreDir() string {
	return managedRuntimePath("pnpm-store-v1", "dsh-desktop-pnpm-store-v1")
}

func managedRuntimePath(homeName, tempName string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".dsh-desktop", homeName)
	}
	return filepath.Join(os.TempDir(), tempName)
}

// workspaceDir returns the directory dsh should run in (DSH_WORKSPACE or home).
func workspaceDir() string {
	if wd := strings.TrimSpace(os.Getenv("DSH_WORKSPACE")); wd != "" {
		return wd
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return ""
}

// checkEnvironment verifies a DSH-compatible Node.js / npm installation and
// logs the resolved paths and version.
func (m *dshManager) checkEnvironment() (nodeInstallation, error) {
	install, err := findCompatibleNodeInstallation(nodeCandidateDirs())
	if err != nil {
		return nodeInstallation{}, fmt.Errorf("未检测到兼容的 Node.js 与 npm。请安装 Node.js %s（https://nodejs.org）后重新打开本应用: %w", nodeVersionHint, err)
	}
	m.logf("node: %s (%s)", install.nodePath, install.version)
	m.logf("npm: %s", install.npmPath)
	return install, nil
}

func nodeCandidateDirs() []string {
	dirs := make([]string, 0, len(nodeBinPaths())+1)
	if nodePath, err := exec.LookPath("node"); err == nil {
		dirs = append(dirs, filepath.Dir(nodePath))
	}
	return append(dirs, nodeBinPaths()...)
}

// findCompatibleNodeInstallation selects the first supported Node.js runtime
// that has npm beside it. This keeps npm and all child shebangs pinned to the
// same installation even when PATH contains an older Node first.
func findCompatibleNodeInstallation(dirs []string) (nodeInstallation, error) {
	seen := make(map[string]struct{}, len(dirs))
	var foundVersions []string
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		cleanDir := filepath.Clean(dir)
		if _, ok := seen[cleanDir]; ok {
			continue
		}
		seen[cleanDir] = struct{}{}

		nodePath, err := exec.LookPath(filepath.Join(cleanDir, "node"))
		if err != nil {
			continue
		}
		versionOutput, err := exec.Command(nodePath, "--version").Output()
		if err != nil {
			continue
		}
		version := strings.TrimSpace(string(versionOutput))
		foundVersions = append(foundVersions, version)
		if !isSupportedNodeVersion(version) {
			continue
		}

		npmPath, err := exec.LookPath(filepath.Join(cleanDir, "npm"))
		if err != nil {
			continue
		}
		return nodeInstallation{nodePath: nodePath, npmPath: npmPath, version: version}, nil
	}
	if len(foundVersions) > 0 {
		return nodeInstallation{}, fmt.Errorf("找到的 Node.js 版本均不受支持或缺少同目录 npm: %s", strings.Join(foundVersions, ", "))
	}
	return nodeInstallation{}, fmt.Errorf("未找到 Node.js 可执行文件")
}

// isSupportedNodeVersion reports whether a runtime can run the pinned dsh. The
// supported range mirrors dsh's `engines.node`: 24.x from 24.22.3, no 25.x,
// 26.x from 26.13.1, and any later major outright. The floors are parsed from
// the constants the recovery message quotes, so the gate and the advice cannot
// drift apart.
func isSupportedNodeVersion(version string) bool {
	var major, minor, patch int
	if _, err := fmt.Sscanf(version, "v%d.%d.%d", &major, &minor, &patch); err != nil {
		return false
	}
	var floor string
	switch major {
	case 24:
		floor = minimumNode24Version
	case 25:
		return false
	case 26:
		floor = minimumNode26Version
	default:
		return major > 26
	}
	var floorMajor, floorMinor, floorPatch int
	if _, err := fmt.Sscanf(floor, "%d.%d.%d", &floorMajor, &floorMinor, &floorPatch); err != nil {
		return false
	}
	if minor != floorMinor {
		return minor > floorMinor
	}
	return patch >= floorPatch
}

// findPort returns the preferred port if free, otherwise a random free port.
func findPort() (int, error) {
	if port, err := tryBind(preferredPort); err == nil {
		return port, nil
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// tryBind reports whether the given localhost port is free and returns it.
func tryBind(port int) (int, error) {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return 0, err
	}
	_ = l.Close()
	return port, nil
}

// logf appends a line to the in-memory ring and the on-disk log file.
func (m *dshManager) logf(format string, args ...interface{}) {
	line := fmt.Sprintf(format, args...)
	m.logsMu.Lock()
	m.logs = append(m.logs, line)
	if len(m.logs) > logMaxLines {
		m.logs = m.logs[len(m.logs)-logMaxLines:]
	}
	m.logsMu.Unlock()
	_ = m.appendLogFile(line)
}

// logsString returns the recent log lines joined as text.
func (m *dshManager) logsString() string {
	m.logsMu.Lock()
	defer m.logsMu.Unlock()
	return strings.Join(m.logs, "\n")
}

// appendLogFile writes a line to ~/.dsh-desktop/logs/dsh.log (best effort).
func (m *dshManager) appendLogFile(line string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	logDir := filepath.Join(home, ".dsh-desktop", "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(logDir, "dsh.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(time.Now().Format("2006-01-02 15:04:05") + " " + line + "\n")
	return err
}
