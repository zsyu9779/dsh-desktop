# Agent Context（多 session 交接上下文）

> 本文件记录 dsh-desktop 项目「手机远程操控」这一工作线的完整上下文，供后续 session（人或 agent）快速接续。
> 最后更新：v0.1.21（适配 DSH 0.4.0-rc.1）发布时（2026-12-29）。

---

## 1. 项目是什么

- **dsh-desktop**：用 Wails（Go + 系统原生 WebView）把官方 `@deepseek-ai/dsh` 的 Web UI 包成桌面壳（类似 Codex 桌面版）。
- **产品方向**：做成「像 Codex 一样用手机远程操控」的 app。核心卖点是**完整体验**（审批 + 通知 + 多设备同步），不是「打洞」。
- 详细产品方案见 `docs/product-spec.md`，Codex 体验对标基准也在其中。

---

## 2. 当前状态

- **分支**：`feature/phone-remote`（从 main 切出）。
- **M1（局域网手机远程）已完成并跑通**（见 §5）。
- **M1.5（安全加固）已完成**（6 张 ticket 全绿，见 §5.5）。提交链（从旧到新）：
  - `52aeead` chore: 忽略 `.scratch/`（本地 tracker）与 `.gocache/`
  - `3fcced1` ticket 01 一次性配对码 + 每设备 JWT
  - `8165536` ticket 02 Content-Encoding（gzip）修复
  - `03e298c` ticket 03 设备注册表 + 吊销 + 列表
  - `fc8ecc8` ticket 04 scope 化（敏感方法默认拒）
  - `fdeee10` ticket 05 LAN HTTPS + 证书指纹
  - `af7038d` ticket 06 设备面板 UI
  - `cea893c` docs: product-spec 回滚（跨 agent 否决 + PWA 仅验证）
- **验证**：`go test ./...` 14 个用例全过；`cd frontend && npm run build`（vite）成功。
- **未跟踪的本地文档**（按用户隐私要求保持未提交，是否提交由用户定）：`CONTEXT.md`、`docs/adr/`、`docs/agents/`、`AGENTS.md`、`docs/remote-control-plan.md`。
- **可删残留**：`session-522.jsonl.zstd.orig.bak`（未跟踪，非本工作线产物）。
- **v0.1.19 已发布（2026-12-27）**，同时包含两条工作线：(a) 应用本体自动更新（2026-11-09 开发，见 §12）；(b) 适配 DSH 0.3.0-rc.5（Node 门禁、pnpm hoisted、readyTimeout、插件与 remote allowlist，见 §11 末尾）。
- **v0.1.20 已发布（2026-12-28）**：修复 v0.1.19 在 DSH 0.3.0-rc.5 下的 iframe 黑屏（`forbidden`）——`embedded_proxy.go` 仅对 capability 鉴权的 iframe 首页 GET 移除 `Sec-Fetch-Site`，`waitReady` 增加 HTML 就绪探测；事故复盘与发布前必检项见 §13。v0.1.19 因该缺陷被取代（tag 保留）。
- **v0.1.21 已发布（2026-12-29）**：适配 DSH 0.4.0-rc.1（5 个预装插件全部保留、4 个升版；默认关闭 0.4 新开启的遥测；storage v3 迁移前备份；remote allowlist 对齐 178 个方法；按 §13 必检项做真实打包 .app 原生 WKWebView 冒烟）。见 §11 末尾与 §13。
- **应用本体自动更新已实现**（2026-11-09，随 v0.1.19 发布）：主界面右下角常驻更新按钮，点击下载 GitHub Release 最新产物、替换并重启应用；与启动页的 DSH 内核热更新互相独立。细节与验证见 §12。
- **「手机远程」入口暂时隐藏**（2026-11-09，用户要求「暂时用不到」）：`frontend/src/main.js` 里 `REMOTE_PANEL_ENTRY_ENABLED = false` 让右上角悬浮入口不再出现；面板 / 配对 / relay 逻辑一行未删。恢复入口只需把开关改回 `true`，再 `cd frontend && npm run build` + `wails build`。

---

## 3. 关键文件

- `remote.go` — 反向代理核心：配对码 + JWT 鉴权、设备吊销、scope 化、HTTPS（自签 CA 签发的 leaf 证书 + 指纹）、gzip Content-Encoding 注入、Host/Origin/Referer 改写、物理网卡选择。
- `pairing.go` — 每设备凭据：Ed25519 密钥对 + 短期 CA 生成/持久化、设备注册表（register/list/revoke/touch）、JWT 签发/校验、leaf 证书签发（issueLeafCert）。
- `remote_polyfill.js` — `crypto.randomUUID` polyfill（`//go:embed` 嵌入）。
- `app.go` — App 绑定：`EnableRemote/DisableRemote/RemoteStatus/RegenerateRemoteToken/ListDevices/RevokeDevice/SetAllowPrivileged`。
- `dsh.go` — dsh 进程生命周期；`augmentedEnv()` 注入 `SSH_CONNECTION=dsh-desktop` 强制 browse 目录选择器。
- `frontend/src/main.js` + `frontend/index.html` — 常驻宿主 + 手机远程面板（二维码 / 设备列表 + 吊销 / 证书指纹 / Host 公钥 / 敏感权限开关）。
- 测试文件：`remote_test.go`（配对/JWT）、`remote_content_test.go`（gzip 注入）、`remote_registry_test.go`（吊销/列表）、`remote_scope_test.go`（scope）、`remote_https_test.go`（证书指纹）。**单一 seam**：反代 upstream 边界（httptest 假上游）。
- `.scratch/phone-remote/` — 本地 issue tracker（`spec.md` + `issues/01~06`），已 gitignore。
- `docs/product-spec.md`、`docs/remote-control-plan.md`、`docs/remote-access.md` — 产品 / 技术 / 使用文档。

---

## 4. 如何运行

```
wails dev     # 开发模式（热重载前端 + Go）
wails build   # 打包 build/bin/dsh-desktop.app
```

- dsh 优先绑 `3080`，被占用则随机端口。
- 远程代理端口固定 `8787`（被占用则随机），现已走 HTTPS。
- `wails dev` 热重载 Go 会**硬杀**应用（不走 shutdown 清理），留孤儿 dsh 进程（`npm → pnpm → node → dsh`），需手动 kill。
- 改前端后记得重新打 dist：`cd frontend && npm run build`。
- 在受限沙箱里跑 Go 时若报 `operation not permitted`（写不进 `~/Library/Caches/go-build`），用 `GOCACHE=$PWD/.gocache go test ./...` 重定向到工作区。

---

## 5. M1 远程的架构与三个关键修复（历史）

架构：手机浏览器 → 桌面壳内反向代理（8787，token 鉴权）→ 改写 Host/Origin → dsh web（127.0.0.1）。

三个关键修复（缺一不可，否则手机 403/报错）：

1. **改写 Host 头**：`httputil.NewSingleHostReverseProxy` 只改 `req.URL.Host`、**不改 `req.Host`**（后者才是真正发出的 Host 头）。必须显式 `req.Host = targetURL.Host`。否则 dsh `/api` trust 栅栏把手机 Host 当外人 → 全 403。
2. **改写 Origin/Referer**：dsh 要求 `Origin` 与 `Host` 一致，否则 403。
3. **注入 crypto.randomUUID polyfill**：该 API 只在安全上下文（HTTPS/localhost）存在，手机走明文 LAN IP 时是 undefined，dsh 前端一发起 API 请求就抛错。

外加：强制 browse 目录选择器（`SSH_CONNECTION=dsh-desktop`）、二维码优先物理网卡（`en*/eth*`）。

---

## 5.5 M1.5 安全加固（M1 之上的新层）

M1 的「单 token + 明文 HTTP + 全权限」升级为：

- **每设备 JWT**：Host 首启生成 Ed25519 密钥对 + 短期 CA，持久化到 `~/.dsh-desktop/`（可用环境变量 `DSH_DESKTOP_STATE` 覆盖）。二维码放**一次性配对码**（TTL 60s、单次），`/?pair=<code>` 完成 Pairing → 登记 Device → 签发短时 JWT（HttpOnly cookie，含 deviceID + scope）。
- **吊销**：设备注册表（`devices.json`）支持 list/revoke/touch；authMiddleware 每次校验 JWT 签名 + 设备仍存在（吊销即 403）+ 刷新 lastActive。
- **scope 化**：DSH 0.1.2 删除了上游 `PRIVILEGED_METHODS`，改由壳自己定策略（默认拒绝 + 白名单）。判定点：URL path `/api/<namespace>/<method>` 是否命中 `remote.go` 的 `remoteAllowedEndpoints` / `remoteAllowedExactPaths`；桌面端 `SetAllowPrivileged(true)` 语义变为「全部放行」。
- **HTTPS**：反代监听改 TLS，证书由 Host CA 签发的 leaf 证书（SAN = dsh-desktop.local + LAN IP），二维码/状态暴露证书 **SHA-256 指纹**供手机 TOFU 固定。
- **Content-Encoding**：Director 请求 `Accept-Encoding: identity`；ModifyResponse 对 gzip 做「解压 → 注入 polyfill → 重压」，避免上游开 gzip 时页面损坏。
- 不变式仍成立：dsh 只监听 loopback，所有入站先过宿主壳鉴权 + 加密层；任务 / 文件 / 凭据 / 会话永不离开 Host。

---

## 6. dsh 内部机制与坑（查源码时很有用）

- dsh 源码位于 pnpm 的内容寻址 store，哈希目录不稳定；可用 `find ~/.dsh-desktop/pnpm-store-v1 -path '*/links/@deepseek-ai/dsh/0.2.2-rc.1/*/node_modules/@deepseek-ai/dsh'` 定位当前包，不要硬编码 dlx/store 哈希。
- `dsh web` = `--profile web` 别名；`dsh-host-webserver` 只允许 host `127.0.0.1` 或 `0.0.0.0`。
- **0.1.5 起 CLI 入口被 `import.meta.main` 守卫**（`apps/cli/src/bin.ts`）：该特性 Node.js 22.18 / 24.2 才有，在 **24.0/24.1 上整个 CLI 会静默退出**——退出码 0、stdout 无任何输出，壳只会白等到 `readyTimeout` 超时。所以 `isSupportedNodeVersion` 对 24 线要求 minor ≥ 2。
  - 已实测（用壳完全相同的 CLI 参数直接跑 `lib/bin.js`）：Node 24.0.0 与 24.1.0（`import.meta.main === undefined`）× dsh 0.1.5-rc.1 → **exit 0、stdout 0 字节**；同样两个 Node × dsh 0.1.2-rc.1 → 正常打印 URL，说明问题由 0.1.5 引入而非 Node 本身；Node 24.19.0（`true`）× 0.1.5-rc.1 → 正常打印 URL。
- **旧 WebKit 缺 `Iterator` 全局**：0.1.5 的 `ui-sidebar-documentpreview` 打包产物在模块作用域求值 `Iterator.prototype.join`，WebKit < Safari 18.4（macOS < 15.4）直接 `Can't find variable: Iterator`，整个 client module 导入失败。壳的处理**不是**禁用该模块，而是用预装的 `dsh-webview-compat`（host-only）经 `webserver/index-inject` 往页面注入一段垫片：`Iterator` 缺失时才用 `Object.getPrototypeOf(Object.getPrototypeOf([][Symbol.iterator]()))` 取到真正的 `%IteratorPrototype%` 再定义 `globalThis.Iterator`——必须挂在真正的原型上，否则库自己补的 `join` 落不到任何迭代器上。注入行渲染在 client module 入口之前（但排在 bundle 注册脚本之后；factory 是延迟执行的，所以够早）。
- **Wails 的 macOS WebView 打不开新窗口**：Wails v2.11.0 darwin 的 `WailsContext` 声明了 `WKUIDelegate`，却没有实现 `webView:createWebViewWithConfiguration:`（Linux/Windows 侧亦然，见上游 issue #1522）。于是 DSH 会话里渲染成 `<a target="_blank">` 的外链（`dsh-web-frontend` 打包产物 `m5`/`_5` 只对 http(s) 加 `target="_blank"`）点击后**无声无息**：不跳转、不报错。壳侧没有导航钩子，DSH 页面又在独立 loopback origin 上、壳的文档脚本够不到，所以用预装的 `dsh-webview-links`（host-only，`webserver/index-inject`）注入一段脚本：仅当 `window.parent !== window`（即被壳 iframe 嵌入；浏览器直开/手机远程是顶层，保持原生行为）时接管 `a[target=_blank]` 的 http(s) 点击，`preventDefault` 后 `postMessage` 给父页；`frontend/src/main.js` 校验 `event.source === harnessFrame.contentWindow` 与 origin 后调用 `App.OpenExternalURL`，Go 侧只放行 http(s) 再走 `runtime.BrowserOpenURL`（与壳的「在浏览器打开」同一路径）。协议串 `dsh-desktop:open-external` 由 `TestWebviewLinksProtocolMatchesShell` 跨文件钉住。
- **`--host 0.0.0.0` 被官方硬拒**（`dsh-web-app/lib/startup.js`）：「would expose remote code execution to the network」。所以不能直接绑公网，只能走反代。
- `/api` trust 栅栏（`dsh-client-connection/lib/index.js` 的 `isTrustedApiRequest`）：Host 必须 loopback 或受信；Origin 必须匹配 Host；`sec-fetch-site` 不能是 cross-site。
- **0.1.2 起上游已无 `PRIVILEGED_METHODS`**：`/api` 只有「信任围栏 + 浏览器会话 cookie」（`dsh-client-connection` 的 `isTrustedApiRequest` + `BrowserAuth`），敏感面的收敛下移到客户端 `ctx.connection.isLoopback`（按 `location.hostname` 判断，仅 UI 层）。因此手机侧权限**由壳的 allowlist 独占**（见 §5.5 与 `remote.go`）。
- 方法名在 URL path：`/api/<method>`（`pathname.slice(5)`），不是 JSON 体。
- `crypto.randomUUID` 是 secure-context-only（`dsh-host-apiproxy/lib/types/fetch/client.js` 用它生成 rpcId）。
- 目录选择器（`dsh-host-directory-picker-auto`）：loopback+darwin → native（`host.pickDirectory`，特权）；检测到 `SSH_CONNECTION`/`SSH_TTY` → browse（`host.listDirectory`，非特权）。
- 存储：`~/.dsh/`（`DSH_HOME` 默认），含 `sessions/`、`storages/workspace.json`、`storages/session_projcache.json`。
- **会话按 workspace 目录分桶**：`~/.dsh/sessions/<cwd 编码>/`。桌面壳默认 `cmd.Dir = workspaceDir()`（`DSH_WORKSPACE` 或用户主目录）。

---

## 7. 环境事实

- 机器：macOS（arm64），Xcode 26.3。Go 在 `/usr/local/go/bin/go`（不在默认 PATH），wails 在 `~/go/bin`。系统 Node 是 `/opt/homebrew/bin/node v24.19.0`——**低于 DSH 0.3.0 的 `^24.22.3 || >=26.13.1`，会被壳门禁拒绝**；真跑验证用的是下载到 `/tmp/dsh-runtime/node` 的 v24.24.0（重开 session 后可能不在）。用户若要用新版 app，需要把系统 Node 升到 24.22.3+ 或 26.13.1+。
- dsh 版本：`@deepseek-ai/dsh@0.3.0-rc.5`（`dsh.go` 的 `dshPackage` 常量固定；运行时可用 `~/.dsh-desktop/config.json` 的 `dshVersion` 覆盖，但**低于编译 pin 的覆盖会被忽略**——旧用户遗留的 `0.2.2-rc.1` 不会把新版拖回旧内核）。0.3.0 起上游 `engines.node ^24.22.3 || >=26.13.1`：壳门禁是 24.x ≥ 24.22.3、25.x 拒绝、26.x ≥ 26.13.1、27+ 放行（`minimumNode24Version` / `minimumNode26Version` / `nodeVersionHint`）。插件兼容规则仍是「`engines.dsh` 优先，未声明时看 dsh peers，`includePrerelease: true`」；`webview-*` 的 peer 为 `^0.1.5-rc.1 || ^0.2.0-rc.2 || ^0.3.0-rc.1`。
- **0.3.0 的 zod 打包缺依赖变通**：`@deepseek-ai/dsh-file-reference` / `@deepseek-ai/dsh-web` 的 `lib/typert.host.js` 都 `import 'zod'` 但未声明；pnpm 默认 GVS 隔离布局下解析失败 → typert-loader 注册失败、UI 6 条控制台错误。壳用 `pnpm@11.28.5` + `--config.node-linker=hoisted`（扁平树，zod 4.6.6 物理落在根 node_modules），dlx 启动与 cachedDSHExecutable 直连都干净。仅升 pnpm 11.28.5 不加 hoisted 不够：11.28 只在 dlx 期注入 ESM NODE_PATH hook，壳二次启动直连 `.bin/dsh` 时仍炸。
- **readyTimeout = 600s**：0.3.0 首次冷启动在本机慢网络实测 296–414s（下载 ~660 包），旧 180s 会在下载中途超时；预热后 cached 直连 2–3s。CI smoke 的 `go test -timeout` 已同步改 12m。
- 端口占用：`3080` = 当前 agent session 的 harness（勿杀）；`8787` = 远程代理（HTTPS）；`5173` = vite。
- 日志：`~/.dsh-desktop/logs/dsh.log`。
- 桌面壳工作目录：默认用户主目录，可用 `DSH_WORKSPACE` 覆盖，`DSH_HOME` 控制 profiles/存储位置。
- **沙箱**：本 session 早期是 workspace-write，Go 默认构建缓存写不进 → 用 `GOCACHE=$PWD/.gocache`；后半程用户已改 danger-full-access（无限制）。
- **`wails` CLI 不在 PATH**：本 session 未跑 wails，所以 `frontend/wailsjs/` 的生成绑定未刷新——`App.js`/`App.d.ts`/`models.ts` 缺 `ListDevices/RevokeDevice/SetAllowPrivileged`，`remoteStatus` 字段还是旧的（带 `token`）。`main.js` 用的是运行时绑定 `window.go.main.App`，功能不受影响；下次 `wails build`/`wails dev` 会自动重新生成。

---

## 8. 决策记录

- 手机端：**原生 app = 唯一交付物**；PWA 仅作内部验证工具（不对外交付）。原生工程独立建仓，不入本仓库（ADR-0003）。
- 付费：**局域网免费 / 公网订阅**；卖「零配置 + 完整体验」，不卖打洞。
- E2E：**信誉卖点，放免费档**，不作付费门槛；扫码即完成密钥交换。
- **跨 agent 统一入口：已否决**——v1 仅适配 dsh，不做 Claude Code / Codex。
- **scope 化**：敏感方法默认对手机拒，桌面端显式授权。
- 市场：都做、**国内先行、iOS 先行**（APNs + Apple 订阅一次接入全球）；上架地区（国内 ICP 备案 vs 海外）**延后到 M3 门槛前再拍板**。
- 北极星：**对标 Codex 体验**——审批 + 通知是灵魂，会话连续性 + 通知闭环是差距所在。
- 域词汇（CONTEXT.md）：Host / Device / Pairing / Session / Goal / Task / Agent（v1=仅 dsh）/ Model provider / Owner。

---

## 9. 下一步（待办）

- **M2 移动端体验层**：审批 / 提问 / 任务在手机端体验打磨（注意：PWA 现在是验证工具，不是交付里程碑）。
- **iOS 壳工程**（独立仓库）：扫码配对 + WKWebView + 预留 APNs；订阅（Apple IAP）在这里收钱。
- **M3 公网**（服务端独立建仓）：relay（出站 WS + E2E）+ 账号 + 订阅 + 推送。门槛前要拍板：上架地区/主体/ICP、登录方式（Sign in with Apple 等）、定价锚点、relay 选型。
- 收尾：README 已在 M1 时提交，M1.5 无需改；删掉 `session-522.jsonl.zstd.orig.bak` 残留。

---

## 10. 重要提醒（给下一个 session）

- 提交用 `git add <具体文件>`，别 `git add -A`；`.scratch/` 与 `.gocache/` 已 gitignore。
- 改 Go 代码后 `wails dev` 会自动重编译 + 重启 app，**远程配对码会变**，手机需重新扫码。
- 杀进程时**别误杀 3080 端口的 harness**（那是当前 agent session 自己）。
- **Go 项目验证 = `gofmt -l` / `go build` / `go vet` / `go test`**；`verify` skill 是 React 专属（yarn/linc/flow），对 Go 不适用。
- 生成绑定（`frontend/wailsjs/`）在 `wails build`/`wails dev` 时自动刷新；手改 main.js 后跑 `cd frontend && npm run build` 重打 dist。
- 未跟踪的本地文档（`CONTEXT.md`、`docs/adr/`、`docs/agents/`、`AGENTS.md`、`docs/remote-control-plan.md`）按用户隐私要求保持未提交；是否提交/推送由用户定。

---

## 11. 适配新 DSH 版本时的预装插件审计（用户要求）

**用户要求：每次让其适配最新 DSH 版本时，都必须先检查预装插件里有没有被上游替代、可以卸载的。**

固定流程（改 `dsh.go` 的 `dshPackage` 之前）：

1. 读新版本 release notes 的「新增功能 / 其他变更」，列出可能与预装插件重叠的上游原生能力；
2. 逐个核对 `preinstall.go` 的 `preinstalledPlugins`（当前：open-editor、diff-review、account-login、webview-compat、webview-links；`agent-preset-compat` 已于 2026-09-24 退役），判断上游是否已原生提供同等能力；
3. 被替代 / 不再需要的移入 `retiredPlugins`（附确切 `cordis.patch.yml` 卸载块），并更新 `README.md` / `README.en.md` 的插件清单；
4. 保留的插件核对 peer 范围能否满足新版本（semver 预发布元组规则：跨 minor 的 rc 不满足 `^0.1.5-rc.1`），不能就更新 + 重建 client bundle；
5. 审计结论记回本节。

**发布前必检项（2026-12-28 v0.1.19 黑屏事故后新增，必做）：**

6. **对比新旧版本的 HTTP 鉴权与来源校验**：上游 `isTrustedApiRequest`、Cookie、Origin / Referer、Fetch Metadata（`Sec-Fetch-Site` / `Sec-Fetch-Dest` / `Sec-Fetch-Mode`）、WebSocket 握手与 CSP；确认 `embedded_proxy.go` / `remote.go` 的改写仍兼容。
7. **真实 WKWebView 请求头回归测试**：`Sec-Fetch-Site: cross-site` + `Sec-Fetch-Dest: iframe`；例外只给 capability 首页 GET，其他路径 / 方法 / 无 capability 仍须拒绝。
8. **HTML 就绪判定**：`waitReady` 经 capability URL（`probeBrowserUI`）拿到 200 + HTML 才算 ready；401 / 403 / 错误页不算。
9. **打包后 app 的原生 WebView 冒烟**：确认会话列表、输入框、模型选择器正常加载。**服务启动成功 ≠ 应用可用**。详见 §13。

**2026-09-24 对 0.1.7-rc.1 的审计（尚未实施，待适配）：**

- `agent-preset-compat`：**已于 2026-09-24 退役**（移入 `retiredPlugins`，`plugins/agent-preset-compat/` 已删）。peer 依赖 `@deepseek-ai/dsh-agent-presets` 已停更（最后版本 0.1.6-alpha.2），0.1.7 改用单数 `@deepseek-ai/dsh-agent-preset`，且 preset 改由插件组合包声明——与它「复制旧目录 preset」的机制冲突。
- `diff-review`：保留，但要适配两点——(a) 设置卡片注册的 `settings.plugin.item` slot 在 0.1.7 已被删除（0.1.5 有 11 处引用、0.1.7 为 0），需改到 `settings.section` / `settings.plugins.tab`；(b) 上游 0.1.7 原生接管了「会话文件改动卡片 + 侧边栏逐文件对比审阅」，与它能力重叠，是否收窄需产品判断。
- 0.1.7 的插件↔DSH 兼容校验用 `semver.satisfies(..., { includePrerelease: true })`（见 `boot/app-boot/src/plugin-compatibility.ts`），实测旧的 `^0.1.5-rc.1` / `^0.1.2-rc.1` 均**满足** `0.1.7-rc.1` → **peer 范围不用改，不会被拒**。
- `webview-compat` / `webview-links`：保留。依赖的 `webserver/index-inject` 事件在 0.1.5-rc.1 与 0.1.7-rc.1 都是 4 处引用，未变。
- `0.1.5-rc.3`（当前 latest）：仅依赖锁定 hotfix（3 commit，只改 `pnpm-lock.yaml` + `verify-package-dependencies.ts`），无 API 变更，不影响插件。

**可卸载性结论（2026-09-24 逐插件复核）：**

- `agent-preset-compat`：**已于 2026-09-24 退役**（`retiredPlugins`）。上游 0.1.7 已无 `@deepseek-ai/dsh-agent-presets`（改为单数 `@deepseek-ai/dsh-agent-preset`），preset 改由插件组合包声明，旧的 `.agent-presets/<id>/` 目录模型需迁移 → 本插件的复制机制失效。本机已确认 0 个 `agentPreset: "code"` 会话。
- `open-editor`：**不能因上游替代而卸载**。0.1.7 原生 `dsh-client-ui-open-in-app`（会话页头把 workspace 打开到已安装应用 + 预览用默认应用打开文件）已覆盖其主要能力，但 `diff-review` 依赖它的 `/open-editor/open` 路由做「在指定行打开」；只能收窄，不能移除。
- `diff-review`：**保留**。原生 `dsh-client-ui-deliverables` 只覆盖「会话文件改动」审阅；git 工作区 staged/unstaged/untracked 的 accept/revert + commit/push/PR + AI 审阅仍独有。
- `webview-compat`：**保留**。0.1.7 的 `client.pdf.js` 仍在模块级求值 `typeof Iterator.prototype.join`（`Iterator` 未定义时同样 ReferenceError）→ 旧 WebKit 仍需垫片。
- `webview-links`：**保留**。根因是 Wails WebView 无法开新窗口，与 DSH 版本无关。
- `dsh-account-login`：**保留**。桌面自有的 Host Account / Relay 登录，上游无对应物。

**待核（尚未跑 live）：** `remote.go` 的 `/api/<ns>/<method>` 精确 allowlist 与 `notify.go` 的 mux 解析是否需对齐 0.1.7 的 Remote 双向流/二进制改动。

**2026-09-24 实施与验证结果（0.1.7-rc.1）：**

- 适配完成：`dsh.go` pin → `@deepseek-ai/dsh@0.1.7-rc.1`；`diff-review` 用本地源码（`~/dsh-plugin-src/dsh-plugin-diff-review`）移植到 0.1.7 并 vendor（版本 0.1.2，重建 `client.js` + `dist/index.js`，client build 把 `@deepseek-ai/dsh-client-store` 设为 external）。
- 收窄：会话变更交由上游 `@deepseek-ai/dsh-client-ui-deliverables` 原生实现；diff-review 保留 git 工作区审阅 + 评论 dock + review-package 渲染 + `settings.plugins.tab`。放弃了「选中文本加入对话」入口（0.1.7 的 `SessionListState` 无 `current`，root scope 的 `shell.overlay` 无 `sessionId`）。
- 验证证据：`npx tsc --noEmit` 0 错误、`npm run build` 通过；桌面 `go build` / `go test` 全绿；隔离 `DSH_HOME` 下真跑 `dsh@0.1.7-rc.1` 到达 ready，Chrome DevTools 打开 UI **零插件控制台错误**（移植前是 `list slot "conversation.chat.turnTail" requires options.id`）。
- 兼容性校验用 `includePrerelease: true`，旧 peer 范围无需改；所有 `dsh.client.inject` 包在 0.1.7 均存在。
- 未覆盖：diff-review 工作区审阅的实际点选交互（只验证了加载与注册无错）；`remote.go`/`notify.go` 走通用代理路径，未单独回归。

**2026-10-19 适配 0.2.1-rc.2：**

- `dsh.go` pin → `@deepseek-ai/dsh@0.2.1-rc.2`。
- 0.2.1 的插件兼容判断改为「`engines.dsh` 优先，否则看 dsh peers」（`boot/app-boot/src/plugin-compatibility.ts`），仍用 `includePrerelease: true`。`^0.1.x` 不再覆盖 `0.2.x`，故 `webview-compat` / `webview-links` 的 `@deepseek-ai/dsh-host-webserver` peer 改为 `^0.1.5-rc.1 || ^0.2.0-rc.2`，版本升到 0.1.1；其余插件无 dsh peers，天然通过。
- 插件源码用 `~/dsh-plugin-src/*` 的 `dsh-0.2.1` 分支、依赖升到 0.2.1-rc.2：`tsc --noEmit` 0 错误、`npm run build` 通过；`diff-review` 的 0.2.1 构建产物与 vendored 版**逐字节相同**，无需重 vendor；`open-editor` 既有 vendored 版可继续用。
- 验证：隔离 `DSH_HOME` 真跑 `dsh@0.2.1-rc.2` 到达 ready，Chrome DevTools 打开 UI **零插件控制台错误**；桌面 `go build` / `go test` 全绿。
- 首次下载注意：0.2.1 依赖较大，慢网络下 3 分钟 `readyTimeout` 可能不够，需先预热 pnpm dlx 缓存。

**2026-10-20 修复 DSH 0.2.x 外链回归（webview-links 0.1.2）：**

- 症状：升级到 DSH 0.2.x 后，会话里的外链点击不再拉起系统浏览器（壳与 DSH 本身都正常启动）。
- 根因：0.2.x 的 `dsh-client-ui-chat` 给 Markdown 外链装了 `onClick`——`preventDefault()` 后按 linkOpening 设置调 `window.open(url, "_blank", "noopener,noreferrer")`（"sidebar" 模式走应用内标签页，不调 `window.open`）。Wails WKWebView 没有 `createWebViewWithConfiguration`，`window.open` 落空；而 `webview-links` 原监听在冒泡阶段、见 `defaultPrevented` 就让位，于是整条桥断掉。
- 修复：注入脚本改为 **override `window.open`**（http(s) 转发父页，其余走原生），保留冒泡阶段的 `_blank` 兜底（只处理没有被应用 claim 的点击），因此 "sidebar" 模式不受影响。`webserver/index-inject` 注入点与 `{kind:'script',placement:'head',text}` 行结构在 0.2.0-rc.2 / 0.2.1-rc.2 未变，且已实际拉取 0.2.0-rc.2 的 index 确认脚本落在 `<head>`。
- 版本：`webview-links` 0.1.1 → 0.1.2；`TestWebviewLinksProtocolMatchesShell` 增加 `window.open` override 与 click/auxclick 兜底断言。
- 验证：Node 行为测试覆盖「顶层不接管 / 嵌入转发 window.open / 非 http 走原生 / 未 claim 的 _blank 转发 / 已 claim 让位 / mailto 不转发」全通过；桌面 `go vet` / `go test` 全绿。
- 下次适配必查：0.2.x 客户端插件体系改为 `window.__ModuleLoader__` 队列；若上游以后原生提供 shell 可注入的外链打开钩子，应退役 `webview-links`。
- 顺带修复：`~/.dsh/profiles/web/cordis.patch.yml` 的 account-login 行被写成 `name: dsh-account-login# 让模型…`（注释黏在标量上，YAML 里 `#` 前无空格不算注释），导致 0.2.x 启动报 `account-login: failed to import`。已修好用户 profile（备份 `cordis.patch.yml.bak-2026-10-20-webview-links`）。

**2026-11-09 适配 0.2.2-rc.1（desktop v0.1.18）：**

- `dsh.go` pin → `@deepseek-ai/dsh@0.2.2-rc.1`。
- **唯一的破坏性项是 Node 基线**：上游 `engines.node` 从「22.19+ / 24.2+」提高到 `>= 24.9.0`。壳侧把 `minimumNodeVersion`/`minimumNode24Version` 两个 floor 收敛成单一 `minimumNodeVersion = "24.9.0"`，`isSupportedNodeVersion` 简化成「同 major 比 minor，否则比 major」，错误提示与 README（中英）同步。
- 插件源码（`~/dsh-plugin-src/*` 分支 `dsh-0.2.2`）依赖升到 0.2.2-rc.1：两个插件 `tsc --noEmit` 均 0 错误；`diff-review` 重建产物与 vendored 版**逐字节相同**，`open-editor` 仅 client bundle 有既有差异，因此**没有重新 vendor**。5 个预装插件按 0.2.2 的兼容规则模拟全部 `compatible`。
- 已核实未变的接口：`webserver/index-inject` 火在 `dsh-client-modules@0.2.2-rc.1` 里仍存在；`dsh web` 的 `--no-open/--host/--port/--trusted-host` 参数仍在。
- 验证：隔离 `DSH_HOME` 真跑 `dsh@0.2.2-rc.1` 到达 ready（4s），Chrome DevTools 打开 UI **零插件控制台错误**；桌面 `go build` / `go test` 全绿。
- 未覆盖：0.2.2 的 Cordis 4.1 / Loader 1.1 / PTC birpc / Session Projection 异步化等改动只在本仓库外部插件范围内验证过 tsc 与加载，没有做功能级回归。

**2026-12-27 适配 0.3.0-rc.5（desktop v0.1.19）：**

- 目标版本：npm `latest` = `@deepseek-ai/dsh@0.3.0-rc.5`（`next` 已有 `0.4.0-rc.1`，未选：它改 Cordis 4.3、服务键分隔符 `.`→`:`、`ctx.on()` 仅接受 EventOptions 等，且仍是 next 通道）。
- **Node 门禁**：`engines.node ^24.22.3 || >=26.13.1`。壳从单一 floor 改为区间：24.x ≥ 24.22.3、25.x 跳过、26.x ≥ 26.13.1、27+ 放行；错误提示与 README（中英）/site 同步。实测 semver 与 `includePrerelease:true` 结果一致。上游 CLI 本身不强制 engines，壳是实际门禁。
- **预装插件审计结论（全部保留，无退役，未改 README 插件清单）：**
  - `open-editor` 0.1.1（不变）：0.3.0 原生 `dsh-host-open-in-app`/`dsh-client-ui-open-in-app` 只能打开已存在**目录**（文件 404）、无行号定位/自定义编辑器；`diff-review` 仍依赖其 `/open-editor/open` 行级打开，不能退役。
  - `diff-review` 0.1.2→**0.1.3**：0.3.0 唯一破坏点是删除了 `@deepseek-ai/dsh-client-ui-settings-plugins` 包与 `settings.plugins.tab` slot；配置卡迁到 `settings.section`（id `diff-review`，order 30）。其余能力（git commit/push/PR、ctx.llm AI review、review-package 卡）保留。0.3.0 的代码审阅/本地变更在默认关闭的 `dsh-experimental-forge-bundle` 里，只能 stage/unstage/restore + 让 agent 建变更请求，无直接 commit/push/PR、无本地 AI review；默认 `ui-deliverables` 审阅 tab 只读。保留。
  - `account-login` 0.1.3→**0.1.4**（仅 react peer 改 `^18.2.0 || ^19.0.0`）：桌面 Host Account→Relay 桥（`relay.codegoround.com` + `account_bridge.go`），上游 DeepSeek 账号与 0.3.0 新 Web 远程连接是另一套，无替代。
  - `webview-compat` 0.1.1→**0.1.2**：0.3.0 `dsh-client-ui-sidebar-documentpreview/lib/client.pdf.js` 仍在模块级求值 `typeof Iterator.prototype.join`；`webserver/index-inject` 与 payload 形状未变。保留。
  - `webview-links` 0.1.2→**0.1.3**：0.3.0 ui-chat `openExternalLink` 在 new-tab / 无 sidebar browser 时仍 `window.open(url,'_blank',...)`，markdown 仍输出 `target=_blank`；上游只在自家 Electron 的 `setWindowOpenHandler` 里处理，无 Wails 可复用 hook。保留。
  - `webview-*` 的 `@deepseek-ai/dsh-host-webserver` peer 加 `|| ^0.3.0-rc.1`，`engines.node` 同步为 `^24.22.3 || >=26.13.1`；其余 3 个插件无 dsh peers/engines.dsh，天然通过兼容检查。
- **启动方式修复（重要）**：上游 0.3.0 的 `dsh-file-reference`/`dsh-web` 的 `typert.host.js` import `zod` 却未声明依赖（0.4.0-rc.1 同样）。旧 `pnpm@11.7.0` GVS 隔离下 zod 不可解析 → `dsh: warning: 1 entry did not activate` + UI 6 条控制台错误（session/control、sessionStatus/follow、dynamicCordisRunner/inventory 等），侧边栏无会话。改为 `pnpm@11.28.5` + `--config.node-linker=hoisted`（dlx 与 cached 直连都干净）；`readyTimeout` 180s→**600s**（冷启动实测 296–414s）；CI smoke timeout 4m→12m。其余 CLI 参数（`web --no-open --host --port --trusted-host`）、就绪输出 `dsh web: http://127.0.0.1:<port>/?token=...`、env、`cordis.patch.yml` schema、`undo...` 行、`webserver/index-inject` 均未变。
- **remote.go**：allowlist 去掉 0.3.0 已删除的 `session/canOpenWorkspacePath`、`session/modelCatalog`、`agentTeams/view|createTask|updateTask`；补 `models/catalog|initializeDefaultModel`、`desktopFiles/canOpen|applications`、`session/events|projections`、`userQuestions/answer|attachWait|holdTimeout|watchTimeout`、`fileUploads/upload`、`sessionStatus/follow|mark`、`workspace/archiveAllSessions|pinSession|unarchiveSession|unpinSession`。新增拒绝上游 0.3.0 的匿名远程连接入口：`/connect`、`/pairing/*`、根路径 `?login=`（非 /api 路径此前一律放行）。notify.go 的 mux/事件/sessionId 形状未变，未改。`remote.go` 的 allowPrivileged 语义不变。
- **update.go**：`pinnedDSHPackage()` 只在 config.json 的 `dshVersion` **高于**编译 pin 时采用（老用户遗留的 `0.2.2-rc.1` 覆盖被忽略，避免新插件跑旧内核）；`SetDSHVersion` 拒绝低于编译 pin 的版本。
- **验证**：见本次发布验证记录（隔离 `DSH_HOME` 真跑 0.3.0-rc.5 + 预装 5 插件，Chrome DevTools 零插件控制台错误；`go test ./...` / `go vet` 全绿）。0.4.0-rc.1 的迁移工作（Cordis 4.3、agent API、workflow/Ralph 移除等）留待其进入 latest。
- **下次适配必查**：上游是否补上 zod 依赖声明（补了可去掉 hoisted 变通）；forge bundle 是否默认开启（会与 diff-review 重叠）；上游 open-in-app 是否支持文件/行号（会与 open-editor 重叠）；0.3.0 的 Web 远程连接 / DeepSeek 账号是否应取代本壳 LAN remote / account-login。
- **⚠️ v0.1.19 发布后黑屏事故（v0.1.20 修复）**：漏审了 0.3.0 `dsh-client-connection` 的 `isTrustedApiRequest` 新增 `Sec-Fetch-Site: cross-site` 拒绝；Wails 以 iframe 从 `wails://wails` 跨站加载 127.0.0.1 的桌面代理，代理未移除该头 → 首页 403 `forbidden`。v0.1.20 仅对 capability 鉴权的 iframe 首页 GET 移除该头，并给 `waitReady` 增加 `probeBrowserUI`（HTTP 200 + HTML）。复盘与发布前必检项见 §13。

**2026-12-29 适配 0.4.0-rc.1（desktop v0.1.21）：**

- 目标版本：npm `latest` = `@deepseek-ai/dsh@0.4.0-rc.1`（`next` 同版本，`alpha` = 0.4.0-alpha.3）。
- **预装插件审计结论（5 个全部 KEEP，无退役、无新增；README 插件名清单不含版本，不变）：**
  - `open-editor` 0.1.1→**0.1.2**：0.4 原生 open-in-app 仍只能打开已存在目录、无行号；`diff-review` 仍依赖其 `/open-editor/open` 行级打开。client.js 仅 sourcemap 变（41480B）。
  - `diff-review` 0.1.3→**0.1.4**：0.4 的 Forge 仍是默认关闭的 opt-in bundle，auto-review 只是工具调用授权；仍无本地 git staged/unstaged 的 accept/revert + commit/push/PR + AI review。client 重建 801483B；deps 同步 0.4.0-rc.1 / cordis ~4.3.0 / schemastery ^3.21.0 / dsh-llm 0.4.0-rc.1；`MessageSourceMap` 类型迁到 `@deepseek-ai/dsh-llm/types`。
  - `account-login` 0.1.4 不变：上游 account/remote-connection 与桌面 Host Account / Relay 桥不是一套。
  - `webview-compat` 0.1.2→**0.1.3**：0.4 documentpreview 的 pdf.js 仍求值 `Iterator.prototype.join`。
  - `webview-links` 0.1.3→**0.1.4**：0.4 的 `openExternalLink` 仍 `window.open`（仅 Electron 有 handler）。
  - `webview-*` 的 `@deepseek-ai/dsh-host-webserver` peer 追加 `|| ^0.4.0-rc.1`。插件兼容规则（engines.dsh 优先，否则 dsh peers，includePrerelease）零 diff；Cordis 4.3 服务键冒号 / `ctx.on` 第三参不影响 5 个预装插件。
- **遥测（0.4 新行为）**：0.4 的 web profile 默认开启 product-analytics + desktop-product-telemetry（0.3 对非 desktop 禁用）。`dsh.go` 新增 `telemetryEnv`，默认注入 `DSH_TELEMETRY_MODE=DISABLED` 保持 0.3 行为；用户显式设置非空 `DSH_TELEMETRY_MODE` 或 `DSH_TELEMETRY_DISABLED` 时遵从用户值。README 中英已注明。
- **HTTP 鉴权**：`api-request-trust.ts` 与 0.3 只有注释 diff（Host → `Sec-Fetch-Site: cross-site` → Origin，无 `Sec-Fetch-Dest` 校验），匿名路由集相同；`embedded_proxy.go` / `remote.go` 信任逻辑无需改（v0.1.20 的 iframe 例外与 `probeBrowserUI` 仍适用，单测回归通过）。
- **remote.go allowlist**：删 `session/page`、`session/search`；加 `agentPresets/label`、`session/resumeQueue`、`session/searchStream`、`workspace/checkResources`、`workspace/updateEnvironment`（175→178）。`remote_scope_test.go` 同步。
- **其他未变**：Node `^24.22.3 || >=26.13.1`、pnpm 11.28.5 + hoisted（0.4 仍有 zod 未声明问题）、`dsh web` 参数 / ready 行 / env、`webserver/index-inject`、notify/mux、插件兼容规则。`workspaceFiles` 参数、`workspace/session-stop` 载荷、流式 session search 为上游内部形状，壳 Go 不解析。`notify.go` 不改。注意 0.4 的 remote API 删除了 `session/page`、`session/search`——壳的远程转发靠 allowlist 拒绝已删除方法，避免误放行。
- **0.4 storage 迁移**：首次启动静默把 `workspace.json`（unit.version 2→3：去 path、加 environments/defaultEnvironmentId）与 schedule 迁到 v3，**不可回退 0.3**。新增 `storage_backup.go` + `storage_backup_test.go`：启动前把 v1/v2 的 `workspace.json` / `schedule.json` 备份到 `$DSH_HOME/backups/pre-0.4.0/`（已存在不覆盖；失败只 log 不阻启动）。
- **验证**：隔离 `DSH_HOME` 真跑 0.4.0-rc.1 + 5 预装插件：冷启 177s、warm 3s、0 typert warning、0 console error；`go test ./...` 全绿；打包 `.app` 原生 WKWebView 冒烟见 §13 v0.1.21 验证记录。

---

## 12. 应用本体自动更新（2026-11-09 开发，随 v0.1.19 于 2026-12-27 发布）

**语义边界**：这里更新的是 dsh-desktop 应用本体（GitHub Release 产物），与 `update.go` 的「DSH 内核版本热更新」（npm registry → 切换 `dshVersion` → 重启 harness）是两套独立机制，事件名也分开（`app-update` vs `dsh-update`），不要混用。

### 后端

- `update_app.go`：`AppVersion` / `CheckAppUpdate` / `StartAppUpdate` 绑定 + `app-update` 事件。
  - **探测**：HEAD `https://github.com/zsyu9779/dsh-desktop/releases/latest`，不跟随跳转，从 `Location: .../releases/tag/vX.Y.Z` 解析 tag。刻意不用 GitHub API（未认证 60 次/小时按 IP 限流，共享出口 IP 很容易打满）。
  - **比较**：`compareAppVersions` 支持 semver 预发布元组规则；只比较稳定 Release。
  - **产物名**：darwin `dsh-desktop-darwin-universal.zip`、windows `dsh-desktop.exe`、linux `dsh-desktop-linux-amd64.tar.gz`，与 `release.yml` / 官网下载页一致。
  - **下载**：流式写盘 + Content-Length 完整性校验 + 1% 粒度进度事件；staging 在 `~/.dsh-desktop/updates/<version>/`。
  - **安装（macOS）**：`ditto -x -k` 解压 → `codesign --verify --deep --strict` 失败即拒装 → 生成 `apply-update.sh` → setsid 启动辅助进程 → 应用退出后辅助进程把旧 bundle 移到 `.update-old`、`ditto` 新 bundle、失败回滚、`xattr -dr com.apple.quarantine`、`open -n` 重启，最后清理 staging。
  - **安装（Windows/Linux）**：同样「退出后替换再启动」；Linux 用 `cp` + `mv`（运行中的旧 inode 不受影响），Windows 用 `move /Y` + `start`。
  - **前置校验**：安装目录可写（temp 探针）、macOS 必须从 `.app` 运行、拒绝 `/Volumes/`（DMG 内运行）。
- `update_helper_unix.go` / `update_helper_windows.go`：辅助进程脱离（`Setsid` / `DETACHED_PROCESS`），保证应用退出后还能替换文件。
- **版本同步**：`wails.json` 的 `info.productVersion` ↔ `update_app.go` 的 `appVersion`；`TestAppVersionMatchesWailsJSON` 在漂移时失败。发版时两个一起改。

### 前端

- `frontend/index.html`：#app 内、#splash 之外、右下角新增 `#app-update`（`#btn-app-update`、dot、label、progress）。
- `frontend/src/main.js`：`appUpdate*` 前缀的独立状态机（idle / checking / latest / available / downloading / installing / restarting / error）；`app-update` 事件订阅；ready 后 600ms 自动检查一次；点击 available 直接 `StartAppUpdate`，其它状态重新检查；所有绑定调用前做 typeof 守卫（旧构建静默降级）。
- `frontend/src/style.css`：文件末尾追加 `.app-update*`（fixed 右下、z-index 40 > iframe 10、玻璃 pill、3px 进度条）。
- **契约测试**：`TestAppUpdateFrontendContract` 读 `frontend/index.html` / `main.js`，钉住 DOM id 与绑定名，防止两端漂移。

### 验证（2026-11-09）

- `go test ./...` 全绿；`go vet ./...` 干净；新增文件 `gofmt` 干净。
- `DSH_UPDATE_LIVE=1 go test -run TestCheckAppUpdateLive` 真实网络通过（当时 latest=v0.1.18、当前=0.1.19 → 无更新，符合预期）。
- `wails build` 成功，自动生成 `AppVersion` / `CheckAppUpdate` / `StartAppUpdate` 绑定与 `main.appUpdateInfo` 模型。
- 真实 release 产物验证 macOS 安装前置链路：下载 `dsh-desktop-darwin-universal.zip` → `ditto -x -k` → `codesign --verify --deep --strict` 通过、`CFBundleShortVersionString=0.1.18`。
- **未做**：真机点击替换并重启（会杀掉当前 app 以及它承载的 agent session）；Windows/Linux 未真机验证（仅编译 + 脚本单测 + 语法检查）。

### 注意

- 发版必须在 GitHub Release 上传上面三个固定文件名产物，否则对应平台的自动更新会报「缺少产物」。
- macOS 从 DMG 直接运行会拒绝自替换（会提示先拖入「应用程序」）；`/Applications` 需要当前用户可写。
- 目前只对 macOS 做签名校验；Windows Authenticode / Linux 校验未做。若后续要更严格，可在 Release 附 SHA-256 清单并在下载后校验。
- 未来若做「统一更新中心」，可把 `app-update` 与启动页的 `dsh-update` 合成一个面板；当前 DSH 内核更新入口仍在启动页。
- 与 DSH 版本覆盖的关系（2026-12-27）：`update.go` 的 `dshVersion` 覆盖仅在高于编译 pin 时生效；旧版遗留的旧覆盖不再生效。应用本体自动更新（本节的 GitHub Release 替换）与 DSH 内核更新（启动页 / npm）仍是两套独立机制。

---

## 13. v0.1.19 黑屏事故复盘与发布前必检项（2026-12-28，v0.1.20 修复）

### 现象与根因

- 升级到 v0.1.19（DSH 0.3.0-rc.5）后，启动窗口黑屏，左上角 `forbidden`，应用不可用。
- 根因：0.3.0 的 `@deepseek-ai/dsh-client-connection` `isTrustedApiRequest()` 新增 `if (header(request.headers, "sec-fetch-site") === "cross-site") return false;`。Wails 以 `wails://wails` 页面 iframe 跨站加载本地反向代理（127.0.0.1），WKWebView 对 iframe 导航带 `Sec-Fetch-Site: cross-site`。`embedded_proxy.go` 已处理 Host / Origin / Referer / Cookie，但没处理 `Sec-Fetch-Site` → 上游 403。
- 为什么没拦住：适配时只审计了 CLI、插件、`webserver/index-inject`、Remote API allowlist，**没对比上游 HTTP 来源校验**；代理测试只发普通 `http.Client` 请求，没带 WKWebView 真实 iframe 头；`waitReady` 只探测上游裸端口（401/200），看到 browserURL 已发布就判 ready；Chrome DevTools 走的是顶层页面加载（不是跨站 iframe），没有复现。
- 教训：**上游服务启动成功 ≠ 桌面应用可用**。版本适配的验收终点必须是用户能正常使用桌面端（打包后的 app + 原生 WebView）。

### 修复（v0.1.20）

- `embedded_proxy.go`：新增 `isCapabilityIframeEntry` —— 只有「有效 query capability + GET + 路径 `/` + `Sec-Fetch-Site: cross-site` + `Sec-Fetch-Dest` 为 `iframe` 或缺省（部分 WebKit 不发 Dest）」时删除 `Sec-Fetch-Site`。其它路径 / 方法 / 无 capability 请求保留 Fetch Metadata，仍由上游来源校验拒绝。
- `dsh.go`：`waitReady` 在 bare upstream 可用后，再用 `probeBrowserUI(ctx, browserURL)` 以 WKWebView 的 iframe 头（`Sec-Fetch-Site: cross-site`、`Sec-Fetch-Dest: iframe`、`Sec-Fetch-Mode: navigate`、`Sec-Fetch-User: ?1`、`Referer: wails://wails/`）请求 WebView 实际会加载的 capability URL；要求 HTTP 200 + `text/html` + body 含 `<html`，否则继续等（日志「嵌入页面尚未就绪: ...」），**401/403/错误页不再算就绪**。
- 测试：`TestEmbeddedProxyAcceptsBrowserCapabilityWithoutUserinfo` 加真实 WKWebView 头与「声明后无 capability 的跨站请求仍 403」；新增 `TestEmbeddedProxyCrossSiteCapabilityExceptionIsScoped`（其他路径、POST、无 Dest 的边界）、`TestWaitReadyRejectsForbiddenIframePage`、`TestProbeBrowserUIRequiresHTML`；`TestWaitReadyDoesNotAcceptUnauthorizedBareURL` 的 fake server 改为 capability URL 返回 HTML。
- 版本：`wails.json` + `update_app.go` → 0.1.20。

### 发布前必检项（以后每次 DSH 版本适配都要做）

1. 对比新旧版本 HTTP 鉴权、Cookie、Origin、Fetch Metadata（`Sec-Fetch-Site` / `Sec-Fetch-Dest` / `Sec-Fetch-Mode` 等）、WebSocket 与 CSP 策略；逐项确认 `embedded_proxy.go` / `remote.go` 仍兼容。
2. 用真实浏览器 / WKWebView 请求头补充代理兼容性回归测试。
3. 首页必须返回正常 HTML 才算就绪；拒绝把 401、403 等错误页当启动成功。
4. 用打包后的 app 做原生 WebView 冒烟测试，确认会话列表、输入框、模型选择器正常加载（Chrome / 浏览器通过不算）。
5. 以上检查写进 `AGENTS.md` 的「dsh 版本适配」流程与本节；结论与证据写回 §11。

### v0.1.20 验证记录

- `go test ./...` 全绿（14.3s）；`go vet ./...` 干净；`gofmt -l` 无输出。
- 新增/更新单测全绿：`TestEmbeddedProxyAcceptsBrowserCapabilityWithoutUserinfo`、`TestEmbeddedProxyCrossSiteCapabilityExceptionIsScoped`、`TestWaitReadyRejectsForbiddenIframePage`、`TestProbeBrowserUIRequiresHTML`、`TestWaitReadyDoesNotAcceptUnauthorizedBareURL`。
- 隔离 `DSH_HOME`：真实 `@deepseek-ai/dsh@0.3.0-rc.5` + 预装 5 插件，经新 `probeBrowserUI` 的 capability URL 探测在约 2.5s（warm cache）到达 ready；日志无「嵌入页面尚未就绪」、无 typert 警告，出现「桌面嵌入页面已连接」。
- 打包后 app 原生 WebView 冒烟：本地 `wails build -platform darwin/arm64` 的 `build/bin/dsh-desktop.app`（v0.1.20，隔离 `DSH_HOME`/`DSH_DESKTOP_STATE`/`DSH_WORKSPACE`）启动成功；preinstall 5 插件 → 0.3.0 约 2s 就绪 → `桌面嵌入页面已连接`；`WebKit.Networking`（29921）与嵌入代理端口 127.0.0.1:64332 建立 ESTABLISHED 连接、app 同时连着 harness 127.0.0.1:64311，确认 WKWebView 经 capability URL 实际加载了 DSH UI（不是 Chrome）。cua 截图/可访问性授权请求超时，未做自动截图断言；用户正在使用的 Codex 本地修复版 0.1.19（同一 Sec-Fetch-Site 修复）实机可用。
- 发布：v0.1.20 tag → GitHub Actions（macos-15-intel universal / windows / linux）→ GitHub Release；site 快照 v0.1.20 随后更新。

### v0.1.21 验证记录（适配 DSH 0.4.0-rc.1）

- `go test ./...` 全绿；`go vet ./...` 干净；`gofmt -l` 无输出。新增/更新单测：`TestBackupLegacyStoragesCopiesV2Units`、`TestBackupLegacyStoragesSkipsMigratedAndMissingUnits`、`TestBackupLegacyStoragesKeepsFirstBackup`、`TestBackupLegacyStoragesIgnoresUnreadableUnit`、`TestBuildCommandDisablesTelemetryByDefault`、`TestBuildCommandRespectsExplicitTelemetryChoice`、`TestTelemetryEnvOnlyDefaultsWhenUnset`，以及 0.4 的 remote allowlist 与 Node 门禁回归。
- 隔离 `DSH_HOME` 真跑 0.4.0-rc.1 + 5 预装插件：冷启 177s、warm 3s、0 typert warning、0 console error（Chrome 顶层页面）。
- 打包后 app 原生 WebView 冒烟：本地 `wails build -platform darwin/arm64` 的 `build/bin/dsh-desktop.app`（v0.1.21，隔离 `DSH_HOME=/tmp/dsh-v21-smoke/home`、`DSH_DESKTOP_STATE`、`DSH_WORKSPACE`）启动成功，监听 127.0.0.1:59563，窗口 10850；`CGWindowListCopyWindowInfo` 拿窗口号 + 系统 `screencapture -l 10850 -o -x /tmp/smoke-win-10850.png`（cua 授权仍 `APP_ACCESS_TIMED_OUT`，不可重试）截图确认原生 WKWebView 已加载 DSH 0.4 主界面：侧边栏（新会话 / 插件 / 自动化任务 / 更多 / 工作区 / 默认工作区）、输入框「描述…」、「请选择模型」、「检查更新」；无 `forbidden`、无黑屏。
- 0.4 新首次运行引导：首屏先弹「预览版说明」确认（`ui-settings-general.welcomeNoticeVersion = '2026-09-28.1'`）；在隔离 profile 的 `cordis.patch.yml` 写入该确认并重启后弹窗消失。随后出现「开始使用」登录 / API Key 弹窗（`AccountOnboarding`，`settings.models.sign-in` slot）——隔离 fresh home 是 signed-out 且无 API key 的正常引导，非缺陷。
- 发布：v0.1.21 tag → GitHub Actions（macos-15-intel universal / windows / linux）→ GitHub Release；site 快照 v0.1.21 随后更新。
