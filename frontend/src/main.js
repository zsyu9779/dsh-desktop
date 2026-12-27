import './style.css';

// Wails v2 injects the runtime and bound Go methods as window globals.
const runtime = window.runtime;
const App = window.go.main.App;

const statusText = document.getElementById('status-text');
const spinner = document.getElementById('spinner');
const progress = document.getElementById('progress');
const actions = document.getElementById('actions');
const actionsReady = document.getElementById('actions-ready');
const remoteEl = document.getElementById('remote');
const logsEl = document.getElementById('logs');
const splash = document.getElementById('splash');
const harnessFrame = document.getElementById('harness-frame');

let harnessURL = '';
let enteringHarness = false;

const btnRemoteToggle = document.getElementById('btn-remote-toggle');
const remoteDetail = document.getElementById('remote-detail');
const remoteQR = document.getElementById('remote-qr');
const remoteURL = document.getElementById('remote-url');
const remoteMeta = document.getElementById('remote-meta');
const remoteHostKey = document.getElementById('remote-host-key');
const remoteCertFp = document.getElementById('remote-cert-fp');
const remoteAllowPrivileged = document.getElementById('remote-allow-privileged');
const remoteDevices = document.getElementById('remote-devices');
const remoteDeviceList = document.getElementById('remote-device-list');
const remoteMessage = document.getElementById('remote-message');
const accountRemote = document.getElementById('account-remote');
const accountRemoteMessage = document.getElementById('account-remote-message');
const accountRemoteSetup = document.getElementById('account-remote-setup');
const accountRemoteQR = document.getElementById('account-remote-qr');
const accountRemoteExpiry = document.getElementById('account-remote-expiry');
const accountRemoteDevices = document.getElementById('account-remote-devices');
const accountRemoteDeviceList = document.getElementById('account-remote-device-list');
const remotePanelTrigger = document.getElementById('btn-remote-panel');
const remotePanel = document.getElementById('remote-panel');
const remotePanelBackdrop = document.getElementById('remote-panel-backdrop');
const remotePanelContent = document.getElementById('remote-panel-content');

// 「手机远程」入口暂时下线：右上角悬浮按钮不再出现，面板、配对、relay 逻辑原样保留。
// 需要恢复入口时把这个开关改回 true 即可。
const REMOTE_PANEL_ENTRY_ENABLED = false;

// Remote control belongs to the running product, not its splash screen. Move
// the existing controls above the DSH iframe so Pairing stays reachable.
remotePanelContent.append(accountRemote, remoteEl);

let remoteEnabled = false;
let remoteSetupPoll = null;
let accountSignedIn = false;

// --- DSH version update check ---
const updateEl = document.getElementById('update');
const updateCurrent = document.getElementById('update-current');
const updateHint = document.getElementById('update-hint');
const updateLatest = document.getElementById('update-latest');
const btnCheckUpdate = document.getElementById('btn-check-update');
const btnUpdate = document.getElementById('btn-update');

let updateBusy = false;

function renderUpdate(info) {
    if (!info) return;
    updateCurrent.textContent = info.current || '—';
    updateEl.hidden = false;
    if (info.error) {
        updateHint.textContent = '检查更新失败（网络不可用或 npm registry 无响应）';
        updateHint.hidden = false;
        btnUpdate.hidden = true;
        return;
    }
    if (info.hasUpdate) {
        updateLatest.textContent = info.latest;
        updateHint.textContent = '发现新版本';
        updateHint.hidden = false;
        btnUpdate.hidden = updateBusy;
    } else {
        updateHint.textContent = '已是最新版本';
        updateHint.hidden = false;
        btnUpdate.hidden = true;
    }
}

function setUpdateBusy(busy, msg) {
    updateBusy = busy;
    btnCheckUpdate.disabled = busy;
    btnUpdate.disabled = busy;
    if (msg) {
        updateHint.textContent = msg;
        updateHint.hidden = false;
    }
    if (busy) btnUpdate.hidden = true;
}

btnCheckUpdate.addEventListener('click', async () => {
    try {
        setUpdateBusy(true, '正在检查更新…');
        renderUpdate(await App.CheckDSHUpdate());
    } catch (err) {
        console.error(err);
        updateHint.textContent = '检查更新失败';
        updateHint.hidden = false;
    } finally {
        setUpdateBusy(false);
    }
});

btnUpdate.addEventListener('click', async () => {
    const target = updateLatest.textContent;
    if (!target) return;
    try {
        setUpdateBusy(true, '正在升级到 ' + target + ' 并重启…');
        await App.SetDSHVersion(target);
        renderUpdate(await App.CheckDSHUpdate());
    } catch (err) {
        console.error(err);
        updateHint.textContent = '升级失败：' + err;
        updateHint.hidden = false;
        setUpdateBusy(false);
    }
});

// --- dsh-desktop app update (self update from GitHub Release) ---
// 与上面「DSH 内核版本」更新是两套独立机制：这里更新的是 dsh-desktop 应用本体，
// 由 Go 后端负责下载、替换 App 并重启，前端只驱动状态展示。
const appUpdateEl = document.getElementById('app-update');
const btnAppUpdate = document.getElementById('btn-app-update');
const appUpdateDot = document.getElementById('app-update-dot');
const appUpdateLabel = document.getElementById('app-update-label');
const appUpdateProgress = document.getElementById('app-update-progress');
const appUpdateProgressBar = document.getElementById('app-update-progress-bar');

let appUpdateState = { state: 'idle', current: '', latest: '', hasUpdate: false, progress: 0, message: '', error: '' };
let appUpdateResetTimer = null;
let appUpdateAutoCheckTimer = null;
let appUpdateChecked = false;
let appUpdateStarting = false;

const APP_UPDATE_BUSY_STATES = ['checking', 'downloading', 'installing', 'restarting'];

function appUpdateBindingAvailable(name) {
    return !!(window.go && window.go.main && window.go.main.App && typeof window.go.main.App[name] === 'function');
}

function appUpdateBusy() {
    return APP_UPDATE_BUSY_STATES.indexOf(appUpdateState.state) !== -1;
}

function clearAppUpdateResetTimer() {
    if (appUpdateResetTimer) {
        window.clearTimeout(appUpdateResetTimer);
        appUpdateResetTimer = null;
    }
}

function renderAppUpdateDot(state) {
    appUpdateDot.classList.toggle(
        'is-accent',
        state === 'available' || state === 'downloading' || state === 'installing' || state === 'restarting',
    );
    appUpdateDot.classList.toggle('is-error', state === 'error');
}

function renderAppUpdate(payload) {
    const prev = appUpdateState;
    const next = Object.assign({}, prev, payload || {});
    next.state = next.state || 'idle';
    next.current = next.current || prev.current || '';
    next.latest = next.latest || prev.latest || '';
    next.message = next.message || '';
    if (next.state !== 'error') next.error = '';
    let percent = Number(next.progress);
    if (!isFinite(percent)) percent = 0;
    next.progress = Math.max(0, Math.min(100, percent));
    appUpdateState = next;

    const state = next.state;
    const busy = APP_UPDATE_BUSY_STATES.indexOf(state) !== -1;
    renderAppUpdateDot(state);
    btnAppUpdate.disabled = busy;

    switch (state) {
        case 'checking':
            appUpdateLabel.textContent = '正在检查…';
            break;
        case 'latest':
            appUpdateLabel.textContent = '已是最新';
            break;
        case 'available':
            appUpdateLabel.textContent = '更新到 v' + (next.latest || '');
            break;
        case 'downloading':
            appUpdateLabel.textContent = '正在下载 ' + Math.round(next.progress) + '%';
            break;
        case 'installing':
            appUpdateLabel.textContent = '正在安装…';
            break;
        case 'restarting':
            appUpdateLabel.textContent = '正在重启…';
            break;
        case 'error':
            appUpdateLabel.textContent = '更新失败，点击重试';
            break;
        default:
            appUpdateLabel.textContent = '检查更新';
    }

    const showProgress = state === 'downloading' || state === 'installing';
    appUpdateProgress.hidden = !showProgress;
    if (showProgress) {
        const shown = state === 'installing' ? 100 : next.progress;
        appUpdateProgressBar.style.width = shown + '%';
    } else {
        appUpdateProgressBar.style.width = '0%';
    }

    const titleParts = [];
    if (next.current) titleParts.push('当前 v' + next.current);
    if (next.latest && next.latest !== next.current) titleParts.push('最新 v' + next.latest);
    let title = titleParts.join(' · ');
    if (state === 'error') {
        title = next.error || next.message || '更新失败';
    } else if (next.message) {
        title = title ? title + ' · ' + next.message : next.message;
    }
    btnAppUpdate.title = title || '检查 dsh-desktop 更新';

    // 「已是最新」只做短暂反馈，4 秒后回落到可点击的「检查更新」。
    clearAppUpdateResetTimer();
    if (state === 'latest') {
        appUpdateResetTimer = window.setTimeout(() => {
            appUpdateResetTimer = null;
            if (appUpdateState.state !== 'latest') return;
            renderAppUpdate({ state: 'idle' });
        }, 4000);
    }
}

async function checkAppUpdate() {
    renderAppUpdate({ state: 'checking' });
    try {
        if (!appUpdateBindingAvailable('CheckAppUpdate')) throw new Error('当前版本不支持应用更新检查');
        const info = await window.go.main.App.CheckAppUpdate();
        if (!info) throw new Error('检查更新未返回结果');
        if (info.error) {
            renderAppUpdate({
                state: 'error',
                current: info.current || appUpdateState.current,
                latest: info.latest || '',
                hasUpdate: false,
                progress: 0,
                error: info.error,
            });
            return;
        }
        appUpdateChecked = true;
        renderAppUpdate({
            state: info.hasUpdate ? 'available' : 'latest',
            current: info.current || '',
            latest: info.latest || '',
            hasUpdate: !!info.hasUpdate,
            progress: 0,
            message: '',
        });
    } catch (err) {
        renderAppUpdate({ state: 'error', error: String((err && err.message) || err) });
    }
}

async function startAppUpdate() {
    if (!appUpdateBindingAvailable('StartAppUpdate')) {
        renderAppUpdate({ state: 'error', error: '当前版本不支持自动更新' });
        return;
    }
    if (appUpdateStarting) return;
    appUpdateStarting = true;
    try {
        await window.go.main.App.StartAppUpdate();
        // StartAppUpdate 立即返回，真正的进度由 app-update 事件推送；
        // 这里先乐观切到下载态，避免 awaiting 与首个事件之间重复点击。
        if (appUpdateState.state === 'available') {
            renderAppUpdate({ state: 'downloading', progress: 0 });
        }
    } catch (err) {
        renderAppUpdate({ state: 'error', error: String((err && err.message) || err) });
    } finally {
        appUpdateStarting = false;
    }
}

function scheduleAppUpdateAutoCheck() {
    if (appUpdateChecked || appUpdateAutoCheckTimer) return;
    appUpdateAutoCheckTimer = window.setTimeout(() => {
        appUpdateAutoCheckTimer = null;
        if (appUpdateChecked) return;
        if (appUpdateState.state !== 'idle') return;
        checkAppUpdate();
    }, 600);
}

function seedAppVersion() {
    if (!appUpdateBindingAvailable('AppVersion')) return;
    window.go.main.App.AppVersion().then((version) => {
        if (!version || appUpdateState.current) return;
        if (appUpdateState.state !== 'idle') return;
        renderAppUpdate({ state: 'idle', current: version });
    }).catch(() => {});
}

btnAppUpdate.addEventListener('click', () => {
    if (appUpdateBusy() || appUpdateStarting) return;
    if (appUpdateState.state === 'available') {
        startAppUpdate();
    } else {
        checkAppUpdate();
    }
});

// --- notify subscription ---
const notifyEl = document.getElementById('notify');
const notifyList = document.getElementById('notify-list');

let notifications = [];
let notifyFilter = '';

function setBusy(busy) {
    spinner.classList.toggle('hidden', !busy);
    progress.classList.toggle('hidden', !busy);
}

function setActionsVisible(visible) {
    actions.hidden = !visible;
}

function showHarness(url) {
    if (!url) return;
    if (!harnessFrame.hidden) {
        harnessURL = url;
        harnessFrame.src = url;
        return;
    }
    if (enteringHarness) return;

    enteringHarness = true;
    harnessURL = url;
    harnessFrame.addEventListener('load', () => {
        enteringHarness = false;
        harnessFrame.hidden = false;
        splash.hidden = true;
    }, { once: true });
    harnessFrame.src = url;
}

// WKWebView can occasionally restore a stale compositor surface after a
// minimise/unminimise cycle. Keeping the Wails document as the top-level page
// preserves the runtime bindings; touching the iframe layer requests a repaint
// without reloading DSH or losing its in-memory UI state.
function refreshHarnessLayer() {
    if (!harnessURL || harnessFrame.hidden) return;
    harnessFrame.classList.remove('repaint');
    void harnessFrame.offsetWidth;
    harnessFrame.classList.add('repaint');
}

function setReadyUI(visible) {
    actionsReady.hidden = !visible;
    remoteEl.hidden = !visible;
    accountRemote.hidden = !visible;
    remotePanelTrigger.hidden = !visible || !REMOTE_PANEL_ENTRY_ENABLED;
    appUpdateEl.hidden = !visible;
    if (!visible) closeRemotePanel();
}

function openRemotePanel() {
    remotePanel.hidden = false;
    remotePanelBackdrop.hidden = false;
    remotePanelTrigger.setAttribute('aria-expanded', 'true');
    App.AccountStatus().then(handleAccountStatus).catch((err) => console.error(err));
    App.RemoteSetupStatus().then(handleRemoteSetup).catch((err) => console.error(err));
    App.RemoteStatus().then(handleRemote).catch((err) => console.error(err));
    refreshRelayAndDevices();
}

function closeRemotePanel() {
    remotePanel.hidden = true;
    remotePanelBackdrop.hidden = true;
    remotePanelTrigger.setAttribute('aria-expanded', 'false');
}

function stopRemoteSetupPoll() {
    if (remoteSetupPoll) window.clearInterval(remoteSetupPoll);
    remoteSetupPoll = null;
}

function startRemoteSetupPoll() {
    stopRemoteSetupPoll();
    remoteSetupPoll = window.setInterval(async () => {
        try {
            handleRemoteSetup(await App.RefreshRemoteSetup());
        } catch (err) {
            console.error(err);
        }
    }, 2000);
}

function renderPairedDevices(devices) {
    accountRemoteDeviceList.innerHTML = '';
    accountRemoteDevices.hidden = !devices || devices.length === 0;
    (devices || []).forEach((device) => {
        const item = document.createElement('li');
        item.className = 'remote-device';
        item.textContent = (device.name || 'Device') + ' · ' + device.deviceID;
        accountRemoteDeviceList.appendChild(item);
    });
}

function handleRemoteSetup(status) {
    if (!status) return;
    accountRemoteMessage.textContent = status.message || '';
    const pending = status.state === 'pending';
    const cancelFailed = status.state === 'cancel-failed';
    accountRemoteSetup.hidden = !pending && !cancelFailed;
    accountRemoteQR.hidden = !pending || !status.qr;
    if (status.qr) accountRemoteQR.src = status.qr;
    accountRemoteExpiry.textContent = pending && status.expiresAt
        ? '此 QR 将于 ' + new Date(status.expiresAt).toLocaleTimeString() + ' 失效'
        : '';
    const start = document.getElementById('btn-account-remote-start');
    start.textContent = pending ? '等待 Device 批准' : '生成配对码';
    start.disabled = !accountSignedIn || pending || cancelFailed;
    document.getElementById('btn-account-remote-refresh').hidden = cancelFailed;
    renderPairedDevices(status.devices);
    if (pending) startRemoteSetupPoll(); else stopRemoteSetupPoll();
}

function handleAccountStatus(status) {
    accountSignedIn = status && status.state === 'signed-in';
	 const validating = status && status.state === 'validating';
	 // 登录入口已收敛到 dsh「设置 → Account 登录」页面（dsh-account-login 插件）；
	 // 外壳面板只保留配对状态展示，不再提供登录按钮。
    document.getElementById('btn-account-remote-start').disabled = !accountSignedIn;
    if (!accountSignedIn) accountRemoteMessage.textContent = '尚未登录：请在 dsh「设置 → Account 登录」用邮箱/密码注册或登录。';
}

function handleRemote(s) {
    if (!s) return;
    remoteEnabled = !!s.enabled;
    btnRemoteToggle.textContent = remoteEnabled ? '关闭' : '开启';
    remoteDetail.hidden = !remoteEnabled;
    if (remoteEnabled) {
        const pairingUrl = s.url ? (s.url + '/?pair=' + s.pairingCode) : '';
        remoteURL.textContent = pairingUrl || s.url || '';
        if (s.qr) {
            remoteQR.src = s.qr;
            remoteQR.hidden = false;
        } else {
            remoteQR.hidden = true;
        }
        renderRemoteMeta(s);
        renderDevices();
    } else {
        remoteMeta.hidden = true;
        remoteDevices.hidden = true;
    }
}

function renderRemoteMeta(s) {
    remoteMeta.hidden = false;
    remoteHostKey.hidden = !s.hostPublicKey;
    remoteCertFp.hidden = !s.certFingerprint;
    remoteHostKey.textContent = s.hostPublicKey ? 'Host 公钥: ' + s.hostPublicKey : '';
    remoteCertFp.textContent = s.certFingerprint ? '证书指纹: ' + s.certFingerprint : '';
    remoteAllowPrivileged.checked = !!s.allowPrivileged;
}

function timeAgo(t) {
    if (!t) return '—';
    const d = new Date(t);
    if (isNaN(d.getTime())) return '—';
    const diff = Date.now() - d.getTime();
    if (diff < 30000) return '在线';
    if (diff < 60000) return '刚刚';
    if (diff < 3600000) return Math.floor(diff / 60000) + ' 分钟前';
    if (diff < 86400000) return Math.floor(diff / 3600000) + ' 小时前';
    return d.toLocaleString();
}

async function renderDevices() {
    try {
        const devices = await App.ListDevices();
        remoteDevices.hidden = false;
        remoteDeviceList.innerHTML = '';
        if (!devices || devices.length === 0) {
            const li = document.createElement('li');
            li.textContent = '(暂无已配对设备)';
            remoteDeviceList.appendChild(li);
            return;
        }
        devices.forEach((d) => {
            const li = document.createElement('li');
            li.className = 'remote-device';
            const name = document.createElement('span');
            name.textContent = (d.name || '设备') + ' · ' + timeAgo(d.lastActive);
            const btn = document.createElement('button');
            btn.className = 'btn btn-quiet';
            btn.textContent = '吊销';
            btn.addEventListener('click', async () => {
                if (!window.confirm(`确认吊销 ${d.name || '此 Device'}？该 Device 将立即失去 LAN 访问。`)) return;
                try {
                    const revoked = await App.RevokeDevice(d.deviceId);
                    if (!revoked) throw new Error('Device 已不在 Pairing 列表中');
                    remoteMessage.textContent = `${d.name || 'Device'} 已吊销。`;
                    renderDevices();
                } catch (err) {
                    remoteMessage.textContent = '吊销失败：' + err;
                }
            });
            li.appendChild(name);
            li.appendChild(btn);
            remoteDeviceList.appendChild(li);
        });
    } catch (err) {
        console.error(err);
    }
}

function typeLabel(t) {
    switch (t) {
        case 'question': return '提问';
        case 'approval': return '待审批';
        case 'completed': return '完成';
        case 'error': return '报错';
        default: return t || '通知';
    }
}

function renderNotifications() {
    notifyList.innerHTML = '';
    const filtered = notifications.filter((n) => !notifyFilter || n.type === notifyFilter);
    filtered.forEach((n) => {
        const li = document.createElement('li');
        li.className = 'notify-item' + (n.read ? ' is-read' : '');
        const badge = document.createElement('span');
        badge.className = 'notify-badge notify-badge-' + (n.type || '');
        badge.textContent = typeLabel(n.type);
        const text = document.createElement('span');
        text.className = 'notify-text';
        text.textContent = n.summary || '';
        li.appendChild(badge);
        li.appendChild(text);
        li.addEventListener('click', () => {
            n.read = true;
            renderNotifications();
            if (n.deepLink) showHarness(n.deepLink);
        });
        notifyList.appendChild(li);
    });
    if (filtered.length === 0) {
        const empty = document.createElement('li');
        empty.className = 'notify-empty';
        empty.textContent = '(暂无通知)';
        notifyList.appendChild(empty);
    }
}

function handleNotification(n) {
    if (!n) return;
    notifications.unshift(Object.assign({}, n, { read: false }));
    notifications.sort((a, b) => (b.ts || 0) - (a.ts || 0));
    if (notifications.length > 50) notifications.length = 50;
    renderNotifications();
    notifyEl.hidden = false;
}

function relayLabel(state) {
    switch (state) {
        case 'connecting': return '正在连接';
        case 'online': return '在线';
        case 'offline': return '离线';
        default: return state || '离线';
    }
}

function handleRelay(s) {
    if (!s) return;
    const el = document.getElementById('relay-status');
    el.hidden = false;
    const dot = document.getElementById('relay-status-dot');
    dot.className = 'relay-status-dot relay-' + (s.state || 'offline');
    const text = document.getElementById('relay-status-text');
    text.textContent = s.message || ('Relay：' + relayLabel(s.state));
}

function transportLabel(t) {
    return t === 'relay' ? 'Relay' : (t === 'lan' ? 'LAN' : (t || '—'));
}

function handleDevices(list) {
    const wrap = document.getElementById('active-devices');
    const ul = document.getElementById('active-device-list');
    if (!list || list.length === 0) {
        wrap.hidden = true;
        return;
    }
    wrap.hidden = false;
    ul.innerHTML = '';
    list.forEach((d) => {
        const li = document.createElement('li');
        li.className = 'remote-device';
        const name = document.createElement('span');
        name.textContent = (d.name || 'Device') + ' · ' + transportLabel(d.transport);
        li.appendChild(name);
        ul.appendChild(li);
    });
}

function refreshRelayAndDevices() {
    App.RelayStatus().then(handleRelay).catch(() => {});
    App.ActiveDevices().then(handleDevices).catch(() => {});
}

function handleStatus(s) {
    if (!s) return;

    switch (s.state) {
        case 'ready':
            statusText.textContent = s.message || 'DeepSeek Harness 已就绪';
            setBusy(false);
            setActionsVisible(false);
            setReadyUI(true);
            // handleStatus('ready') 会被重复触发，scheduleAppUpdateAutoCheck 内部用
            // appUpdateChecked 去重，只在首次 ready 后延迟检查一次应用更新。
            scheduleAppUpdateAutoCheck();
            document.getElementById('btn-enter').onclick = () => showHarness(s.url);
            App.RemoteStatus().then(handleRemote).catch((err) => console.error(err));
            App.RemoteSetupStatus().then(handleRemoteSetup).catch((err) => console.error(err));
            // The DSH workspace is the product's home. Remote setup remains
            // reachable from the floating control above the iframe.
            showHarness(s.url);
            break;

        case 'starting':
            statusText.textContent = s.message || '正在启动…';
            setBusy(true);
            setActionsVisible(false);
            setReadyUI(false);
            break;

        default: // error | exited
            statusText.textContent = s.message || '启动失败';
            setBusy(false);
            setActionsVisible(true);
            setReadyUI(false);
            break;
    }
}

document.getElementById('btn-retry').addEventListener('click', () => App.Retry());
remotePanelTrigger.addEventListener('click', openRemotePanel);
document.getElementById('btn-remote-panel-close').addEventListener('click', closeRemotePanel);
remotePanelBackdrop.addEventListener('click', closeRemotePanel);
document.getElementById('btn-node').addEventListener('click', () => App.OpenNodeJS());
document.getElementById('btn-browser').addEventListener('click', () => App.OpenInBrowser());
document.getElementById('btn-quit').addEventListener('click', () => App.Quit());
document.getElementById('btn-logs').addEventListener('click', async () => {
    try {
        const logs = await App.Logs();
        logsEl.hidden = false;
        logsEl.textContent = logs || '(无日志)';
    } catch (err) {
        console.error(err);
    }
});

btnRemoteToggle.addEventListener('click', async () => {
    try {
        if (remoteEnabled) {
            await App.DisableRemote();
            handleRemote(await App.RemoteStatus());
        } else {
            handleRemote(await App.EnableRemote());
        }
    } catch (err) {
        console.error(err);
    }
});

document.getElementById('btn-remote-regen').addEventListener('click', async () => {
    try {
        handleRemote(await App.RegenerateRemoteToken());
    } catch (err) {
        console.error(err);
    }
});

document.getElementById('btn-account-remote-start').addEventListener('click', async () => {
    try {
        handleRemoteSetup(await App.StartRemoteSetup());
    } catch (err) {
        accountRemoteMessage.textContent = 'Remote setup 失败：' + err;
    }
});



document.getElementById('btn-account-remote-refresh').addEventListener('click', async () => {
    try {
        handleRemoteSetup(await App.RefreshRemoteSetup());
    } catch (err) {
        accountRemoteMessage.textContent = '刷新失败：' + err;
    }
});

document.getElementById('btn-account-remote-cancel').addEventListener('click', async () => {
    try {
        handleRemoteSetup(await App.CancelRemoteSetup());
    } catch (err) {
        accountRemoteMessage.textContent = '已在本机取消；server 同步失败：' + err;
        handleRemoteSetup(await App.RemoteSetupStatus());
    }
});

remoteAllowPrivileged.addEventListener('change', async () => {
    try {
        await App.SetAllowPrivileged(remoteAllowPrivileged.checked);
    } catch (err) {
        console.error(err);
    }
});

document.getElementById('btn-remote-copy').addEventListener('click', async () => {
    const text = remoteURL.textContent;
    if (!text) return;
    try {
        await navigator.clipboard.writeText(text);
    } catch (err) {
        const range = document.createRange();
        range.selectNodeContents(remoteURL);
        const sel = window.getSelection();
        sel.removeAllRanges();
        sel.addRange(range);
        document.execCommand('copy');
        sel.removeAllRanges();
    }
});

document.getElementById('btn-notify-clear').addEventListener('click', () => {
    notifications.length = 0;
    renderNotifications();
    notifyEl.hidden = true;
});

document.querySelectorAll('.notify-filter-btn').forEach((btn) => {
    btn.addEventListener('click', () => {
        notifyFilter = btn.dataset.type || '';
        document.querySelectorAll('.notify-filter-btn').forEach((b) => b.classList.toggle('is-active', b === btn));
        renderNotifications();
    });
});

// External links in a session render as target="_blank". A real browser opens
// them in a new tab; this app's WKWebView has no new-window handler, so the
// click is swallowed. The dsh-webview-links plugin injected into DSH catches it
// and posts the URL here; route it through the Go binding so the system browser
// opens it — the same path the "在浏览器打开" button uses.
window.addEventListener('message', (event) => {
    if (event.source !== harnessFrame.contentWindow) return;
    if (harnessURL && event.origin !== new URL(harnessURL).origin) return;
    const message = event.data;
    if (!message || message.type !== 'dsh-desktop:open-external' || typeof message.url !== 'string') return;
    App.OpenExternalURL(message.url).catch((err) => console.error(err));
});

runtime.EventsOn('status', handleStatus);
runtime.EventsOn('remote', handleRemote);
runtime.EventsOn('dsh-update', renderUpdate);
runtime.EventsOn('app-update', renderAppUpdate);
runtime.EventsOn('notifications', handleNotification);
runtime.EventsOn('relay', handleRelay);
runtime.EventsOn('devices', handleDevices);
runtime.EventsOn('account', handleAccountStatus);
App.Status().then(handleStatus).catch((err) => console.error(err));
App.AccountStatus().then(handleAccountStatus).catch((err) => console.error(err));
App.DSHVersion().then((v) => { updateCurrent.textContent = v || '—'; }).catch(() => {});
seedAppVersion();
refreshRelayAndDevices();
window.setInterval(refreshRelayAndDevices, 10000);

window.addEventListener('focus', () => { refreshHarnessLayer(); refreshRelayAndDevices(); });
window.addEventListener('pageshow', refreshHarnessLayer);
document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') refreshHarnessLayer();
});
