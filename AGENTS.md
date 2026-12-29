## Agent skills

### Issue tracker

Issues and specs live as local markdown files under `.scratch/<feature>/` — never pushed to GitHub. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical triage roles recorded as a `Status:` line in each issue file: `needs-triage` / `needs-info` / `ready-for-agent` / `ready-for-human` / `wontfix`. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `CONTEXT.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.

## dsh 版本适配

用户要求「适配最新版本」时，改 `dsh.go` 的 `dshPackage` pin **之前**，必须先做一次**预装插件审计**（用户明确要求，每次都做）：

1. 对照新版本 release notes 与上游包，逐个核对 `preinstall.go` 的 `preinstalledPlugins`：是否有上游原生能力已取代它。
2. 被取代 / 不再需要的，移入 `retiredPlugins`（带确切的 `cordis.patch.yml` 卸载块），并同步 `README.md` / `README.en.md` 的预装插件列表。
3. 保留的插件，检查其对 `@deepseek-ai/dsh-*` 的 peer 范围是否覆盖新版本（semver 预发布元组规则：跨 minor 的 rc 不满足 `^0.1.5-rc.1`），不覆盖就更新并重建。
4. 把结论（保留 / 退役 / 新增）写进 `agent_context.md` 的「适配新 DSH 版本」一节。

改 pin 前 / 发布前还必须做（2026-12-28 v0.1.19 黑屏事故后新增，完整复盘见 `agent_context.md` §13）：

5. **对比新旧版本的 HTTP 鉴权与来源校验**：上游 `isTrustedApiRequest`（Host / Origin / `Sec-Fetch-Site`）、Cookie、Referer、Fetch Metadata、WebSocket 握手、CSP；逐项确认 `embedded_proxy.go` / `remote.go` 的改写仍然兼容。0.3.0 的 `Sec-Fetch-Site: cross-site` 拒绝就是从这里漏过去的。
6. **真实 WKWebView 请求头回归**：在 `embedded_proxy_test.go` 用 `Sec-Fetch-Site: cross-site` + `Sec-Fetch-Dest: iframe` 等真实 iframe 请求头覆盖代理；例外仅限 capability 首页 GET，其他路径 / 方法 / 无 capability 请求仍要拒绝。
7. **HTML 就绪判定**：`waitReady` 必须经 WebView 实际加载的 capability URL 拿到 200 + `text/html`（`probeBrowserUI`）；401 / 403 / 错误页不能算 ready。
8. **打包后 app 的原生 WebView 冒烟**：发布前实际启动 `.app`，确认会话列表、输入框、模型选择器正常加载，无 `forbidden` / 黑屏。**服务启动成功 ≠ 桌面应用可用**；Chrome 或普通浏览器里通过不算数。