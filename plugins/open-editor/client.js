window.__ModuleLoader__.load({
	id: "dsh-plugin-open-editor",
	factory: function (require) {
		var module = { exports: {} };
		var exports = module.exports;
		(function (module, exports, require) {
"use strict";
var __defProp = Object.defineProperty;
var __getOwnPropDesc = Object.getOwnPropertyDescriptor;
var __getOwnPropNames = Object.getOwnPropertyNames;
var __hasOwnProp = Object.prototype.hasOwnProperty;
var __export = (target, all) => {
  for (var name2 in all)
    __defProp(target, name2, { get: all[name2], enumerable: true });
};
var __copyProps = (to, from, except, desc) => {
  if (from && typeof from === "object" || typeof from === "function") {
    for (let key of __getOwnPropNames(from))
      if (!__hasOwnProp.call(to, key) && key !== except)
        __defProp(to, key, { get: () => from[key], enumerable: !(desc = __getOwnPropDesc(from, key)) || desc.enumerable });
  }
  return to;
};
var __toCommonJS = (mod) => __copyProps(__defProp({}, "__esModule", { value: true }), mod);

// src/client/index.tsx
var index_exports = {};
__export(index_exports, {
  apply: () => apply,
  inject: () => inject,
  name: () => name
});
module.exports = __toCommonJS(index_exports);
var import_react = require("react");
var import_jsx_runtime = require("react/jsx-runtime");
var name = "open-editor";
var inject = ["sessions", "slots", "locale"];
var LOCALE_NS = "open-editor";
var CATALOG_URL = "open-editor/editors";
var OPEN_URL = "open-editor/open";
var STYLE_TAG = "dsh-plugin-open-editor/action.css";
var ACTION_CSS = `
.dsoe-root{position:relative;display:inline-flex;align-items:center}
.dsoe-trigger{min-height:28px;color:var(--dsw-alias-label-tertiary);cursor:pointer;background:0 0;border:0;border-radius:6px;align-items:center;gap:4px;padding:3px 6px;font:inherit;font-size:12px;line-height:18px;display:inline-flex}
.dsoe-trigger:hover,.dsoe-trigger:focus-visible{color:var(--dsw-alias-label-secondary)}
.dsoe-trigger[disabled]{cursor:default;opacity:.55}
.dsoe-trigger-main{padding-right:2px}
.dsoe-caret{display:inline-flex;align-items:center;padding:0 2px}
.dsoe-caret svg{transition:transform .12s}
.dsoe-caret-open svg{transform:rotate(180deg)}
.dsoe-label{margin-left:2px}
.dsoe-menu{z-index:100;box-sizing:border-box;border:1px solid var(--dsw-alias-border-l2);background:var(--dsw-specific-menu);min-width:210px;max-width:min(320px,calc(100vw - 32px));box-shadow:var(--dsw-shadow-lv3);border-radius:12px;flex-direction:column;gap:1px;margin:0;padding:4px;list-style:none;display:flex;position:absolute;top:calc(100% + 5px);left:0}
.dsoe-head{color:var(--dsw-alias-label-tertiary);font-size:11px;line-height:16px;padding:5px 8px 4px}
.dsoe-path{color:var(--dsw-alias-label-secondary);font-family:var(--dsw-font-mono);font-size:11px;line-height:16px;white-space:nowrap;text-overflow:ellipsis;padding:0 8px 6px;max-width:280px;overflow:hidden}
.dsoe-item{box-sizing:border-box;width:100%;min-height:32px;color:var(--dsw-alias-label-primary);border-radius:8px;align-items:center;gap:8px;padding:6px 8px;font:inherit;font-size:13px;line-height:18px;cursor:pointer;background:0 0;border:0;text-align:left;display:flex}
.dsoe-item:hover:not(:disabled){background:var(--dsw-alias-interactive-bg-hover)}
.dsoe-item:disabled{color:var(--dsw-alias-label-tertiary);cursor:default;opacity:.55}
.dsoe-item-label{flex:1;min-width:0;white-space:nowrap;text-overflow:ellipsis;overflow:hidden}
.dsoe-item-mark{flex:none;display:inline-flex;align-items:center}
.dsoe-item-missing{flex:none;color:var(--dsw-alias-label-tertiary);font-size:11px}
.dsoe-sep{height:1px;background:var(--dsw-alias-border-l1);margin:4px 8px;flex:none}
.dsoe-notice{box-sizing:border-box;width:100%;border-radius:8px;align-items:center;gap:6px;padding:6px 8px;font-size:12px;line-height:16px;display:flex}
.dsoe-notice-ok{color:var(--dsw-alias-state-success-primary)}
.dsoe-notice-error{color:var(--dsw-alias-state-error-primary)}
.dsoe-spinner{flex:none;width:12px;height:12px;border-radius:50%;border:2px solid var(--dsw-alias-border-l2);border-top-color:var(--dsw-alias-label-secondary);animation:dsoe-spin .8s linear infinite}
@keyframes dsoe-spin{to{transform:rotate(360deg)}}
`;
if (typeof document !== "undefined" && document.querySelector(`style[data-plugin-css=${JSON.stringify(STYLE_TAG)}]`) === null) {
  const tag = document.createElement("style");
  tag.dataset.plugin = "dsh-plugin-open-editor";
  tag.dataset.pluginCss = STYLE_TAG;
  tag.textContent = ACTION_CSS;
  document.head.appendChild(tag);
}
var zh = {
  "button.label": "\u5728\u7F16\u8F91\u5668\u4E2D\u6253\u5F00",
  "button.aria": "\u5728\u7F16\u8F91\u5668\u4E2D\u6253\u5F00\u5F53\u524D\u9879\u76EE\uFF08\u70B9\u51FB\u6253\u5F00\u9ED8\u8BA4\u7F16\u8F91\u5668\uFF0C\u70B9\u51FB\u7BAD\u5934\u9009\u62E9\u7F16\u8F91\u5668\uFF09",
  "menu.title": "\u6253\u5F00\u5F53\u524D\u9879\u76EE",
  "menu.openDefault": "\u7528\u9ED8\u8BA4\u7F16\u8F91\u5668\u6253\u5F00",
  "notice.opened": "\u5DF2\u7528 {name} \u6253\u5F00",
  "notice.failed": "\u6253\u5F00\u5931\u8D25",
  "notice.editorMissing": "\u672A\u627E\u5230 {name}\uFF0C\u8BF7\u68C0\u67E5\u662F\u5426\u5B89\u88C5\u5E76\u52A0\u5165 PATH",
  "notice.noPath": "\u5F53\u524D\u4F1A\u8BDD\u6CA1\u6709\u9879\u76EE\u76EE\u5F55",
  "notice.busy": "\u6B63\u5728\u6253\u5F00\u2026",
  "status.missing": "\u672A\u5B89\u88C5",
  "status.default": "\u9ED8\u8BA4"
};
var en = {
  "button.label": "Open in editor",
  "button.aria": "Open the current project in an editor (click to open the default editor, click the arrow to choose)",
  "menu.title": "Open current project",
  "menu.openDefault": "Open with default editor",
  "notice.opened": "Opened with {name}",
  "notice.failed": "Failed to open",
  "notice.editorMissing": "{name} not found \u2014 is it installed and on PATH?",
  "notice.noPath": "This session has no project directory",
  "notice.busy": "Opening\u2026",
  "status.missing": "not installed",
  "status.default": "default"
};
function IconFolderOpen() {
  return /* @__PURE__ */ (0, import_jsx_runtime.jsx)("svg", { width: "14", height: "14", viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: "2", strokeLinecap: "round", strokeLinejoin: "round", "aria-hidden": "true", children: /* @__PURE__ */ (0, import_jsx_runtime.jsx)("path", { d: "m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2" }) });
}
function IconChevronDown() {
  return /* @__PURE__ */ (0, import_jsx_runtime.jsx)("svg", { width: "12", height: "12", viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: "2", strokeLinecap: "round", strokeLinejoin: "round", "aria-hidden": "true", children: /* @__PURE__ */ (0, import_jsx_runtime.jsx)("path", { d: "m6 9 6 6 6-6" }) });
}
function IconCheck() {
  return /* @__PURE__ */ (0, import_jsx_runtime.jsx)("svg", { width: "12", height: "12", viewBox: "0 0 24 24", fill: "none", stroke: "currentColor", strokeWidth: "2.5", strokeLinecap: "round", strokeLinejoin: "round", "aria-hidden": "true", children: /* @__PURE__ */ (0, import_jsx_runtime.jsx)("path", { d: "M20 6 9 17l-5-5" }) });
}
function OpenEditorAction({ sessionId, useSessions, t }) {
  const cwd = useSessions((s) => s.byId[sessionId]?.cwd);
  const [open, setOpen] = (0, import_react.useState)(false);
  const [catalog, setCatalog] = (0, import_react.useState)(null);
  const [busyId, setBusyId] = (0, import_react.useState)(null);
  const [notice, setNotice] = (0, import_react.useState)(null);
  const rootRef = (0, import_react.useRef)(null);
  const triggerRef = (0, import_react.useRef)(null);
  const noticeTimer = (0, import_react.useRef)(void 0);
  (0, import_react.useEffect)(() => {
    let alive = true;
    void fetch(CATALOG_URL, { headers: { accept: "application/json" } }).then((res) => res.ok ? res.json() : null).then((data) => {
      if (alive && data) setCatalog(data);
    }).catch(() => {
    });
    return () => {
      alive = false;
    };
  }, []);
  (0, import_react.useEffect)(() => {
    if (!open) return;
    const closeOutside = (event) => {
      if (event.target instanceof Node && !rootRef.current?.contains(event.target)) setOpen(false);
    };
    const closeOnKey = (event) => {
      if (event.key === "Escape") {
        setOpen(false);
        triggerRef.current?.focus();
      }
    };
    document.addEventListener("pointerdown", closeOutside);
    document.addEventListener("keydown", closeOnKey);
    return () => {
      document.removeEventListener("pointerdown", closeOutside);
      document.removeEventListener("keydown", closeOnKey);
    };
  }, [open]);
  (0, import_react.useEffect)(() => {
    if (!notice) return;
    noticeTimer.current = setTimeout(() => setNotice(null), 3e3);
    return () => clearTimeout(noticeTimer.current);
  }, [notice]);
  const labelOf = (id) => catalog?.editors.find((e) => e.id === id)?.label ?? id;
  const defaultEditor = catalog?.default;
  const defaultLabel = defaultEditor ? labelOf(defaultEditor) : "";
  const openEditor = async (editor) => {
    if (!cwd) {
      setNotice({ kind: "error", text: t("notice.noPath") });
      return;
    }
    setBusyId(editor);
    setNotice(null);
    try {
      const res = await fetch(OPEN_URL, {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify({ editor, path: cwd })
      });
      const data = await res.json().catch(() => null);
      if (res.ok && data?.ok) {
        setNotice({ kind: "ok", text: t("notice.opened", { name: data.label }) });
      } else if (data && !data.ok && data.code === "editor-not-found") {
        const name2 = data.error?.match(/^(.+?) is not installed/)?.[1] ?? editor;
        setNotice({ kind: "error", text: t("notice.editorMissing", { name: name2 }) });
      } else {
        setNotice({ kind: "error", text: data && !data.ok ? data.error : t("notice.failed") });
      }
    } catch {
      setNotice({ kind: "error", text: t("notice.failed") });
    } finally {
      setBusyId(null);
      setOpen(false);
    }
  };
  const editors = (0, import_react.useMemo)(() => catalog?.editors ?? [], [catalog]);
  if (!cwd) return null;
  const busy = busyId !== null;
  return /* @__PURE__ */ (0, import_jsx_runtime.jsxs)("div", { ref: rootRef, className: "dsoe-root", children: [
    /* @__PURE__ */ (0, import_jsx_runtime.jsxs)(
      "button",
      {
        ref: triggerRef,
        type: "button",
        className: "dsoe-trigger",
        "aria-label": t("button.aria"),
        disabled: busy,
        onClick: () => {
          if (defaultEditor) void openEditor(defaultEditor);
          else setOpen((v) => !v);
        },
        children: [
          busy ? /* @__PURE__ */ (0, import_jsx_runtime.jsx)("span", { className: "dsoe-spinner", "aria-hidden": "true" }) : /* @__PURE__ */ (0, import_jsx_runtime.jsx)(IconFolderOpen, {}),
          /* @__PURE__ */ (0, import_jsx_runtime.jsx)("span", { className: "dsoe-label", children: busy ? t("notice.busy") : defaultLabel || t("button.label") })
        ]
      }
    ),
    /* @__PURE__ */ (0, import_jsx_runtime.jsx)(
      "button",
      {
        type: "button",
        className: `dsoe-trigger dsoe-caret${open ? " dsoe-caret-open" : ""}`,
        "aria-label": t("menu.title"),
        "aria-expanded": open,
        disabled: busy,
        onClick: () => setOpen((v) => !v),
        children: /* @__PURE__ */ (0, import_jsx_runtime.jsx)(IconChevronDown, {})
      }
    ),
    open ? /* @__PURE__ */ (0, import_jsx_runtime.jsxs)("ul", { className: "dsoe-menu", role: "menu", "aria-label": t("menu.title"), children: [
      /* @__PURE__ */ (0, import_jsx_runtime.jsx)("li", { className: "dsoe-head", role: "presentation", children: t("menu.title") }),
      /* @__PURE__ */ (0, import_jsx_runtime.jsx)("li", { className: "dsoe-path", role: "presentation", title: cwd, children: cwd }),
      editors.map((editor, index) => {
        const isDefault = editor.id === defaultEditor;
        const isFileManager = editor.id === "explorer";
        return /* @__PURE__ */ (0, import_jsx_runtime.jsxs)("li", { role: "none", children: [
          isFileManager && index > 0 ? /* @__PURE__ */ (0, import_jsx_runtime.jsx)("div", { className: "dsoe-sep", role: "separator" }) : null,
          /* @__PURE__ */ (0, import_jsx_runtime.jsxs)(
            "button",
            {
              type: "button",
              role: "menuitem",
              className: "dsoe-item",
              disabled: !editor.available,
              onClick: () => void openEditor(editor.id),
              children: [
                /* @__PURE__ */ (0, import_jsx_runtime.jsx)("span", { className: "dsoe-item-mark", children: isDefault ? /* @__PURE__ */ (0, import_jsx_runtime.jsx)(IconCheck, {}) : null }),
                /* @__PURE__ */ (0, import_jsx_runtime.jsx)("span", { className: "dsoe-item-label", children: editor.label }),
                !editor.available ? /* @__PURE__ */ (0, import_jsx_runtime.jsx)("span", { className: "dsoe-item-missing", children: t("status.missing") }) : isDefault ? /* @__PURE__ */ (0, import_jsx_runtime.jsx)("span", { className: "dsoe-item-missing", children: t("status.default") }) : null
              ]
            }
          )
        ] }, editor.id);
      }),
      notice ? /* @__PURE__ */ (0, import_jsx_runtime.jsx)("li", { className: `dsoe-notice dsoe-notice-${notice.kind}`, role: "status", children: notice.text }) : null
    ] }) : null
  ] });
}
function apply(ctx) {
  ctx.effect(() => ctx.locale.register(LOCALE_NS, { zh, en }), "open-editor: locale dictionary");
  ctx.slots.inject(
    "conversation.session.header.actions",
    () => ctx.slots.register(
      {
        name: "conversation.session.header.actions",
        id: "open-editor",
        order: 60,
        locale: LOCALE_NS
      },
      OpenEditorAction
    )
  );
}
//# sourceMappingURL=data:application/json;base64,ewogICJ2ZXJzaW9uIjogMywKICAic291cmNlcyI6IFsic3JjL2NsaWVudC9pbmRleC50c3giXSwKICAic291cmNlc0NvbnRlbnQiOiBbIi8qKlxuICogT3Blbi1pbi1lZGl0b3IgcGx1Z2luIFx1MjAxNCBjbGllbnQgaGFsZi5cbiAqXG4gKiBDb250cmlidXRlcyBvbmUgY29udHJvbCB0byB0aGUgc2Vzc2lvbiBoZWFkZXIncyBhY3Rpb24gcm93XG4gKiAoYGNvbnZlcnNhdGlvbi5zZXNzaW9uLmhlYWRlci5hY3Rpb25zYCk6IGEgc3BsaXQgdHJpZ2dlciB0aGF0IG9wZW5zIHRoZVxuICogY3VycmVudCBzZXNzaW9uJ3Mgd29ya3NwYWNlIGRpcmVjdG9yeSBpbiB5b3VyIGVkaXRvci5cbiAqXG4gKiAtIFRoZSBtYWluIHBhcnQgb2YgdGhlIHRyaWdnZXIgb3BlbnMgdGhlIGNvbmZpZ3VyZWQgZGVmYXVsdCBlZGl0b3JcbiAqICAgKHVzdWFsbHkgVlMgQ29kZSkgd2l0aCBvbmUgY2xpY2sgXHUyMDE0IHRoZSBDb2RleC1zdHlsZSBmYXN0IHBhdGguXG4gKiAtIFRoZSBjYXJldCBvcGVucyBhIHBpY2tlciBsaXN0aW5nIGV2ZXJ5IGJ1aWx0LWluIGVkaXRvciBwbHVzIHRoZSBPUyBmaWxlXG4gKiAgIG1hbmFnZXI7IGVudHJpZXMgdGhlIGhvc3QgY291bGQgbm90IGZpbmQgb24gUEFUSCByZW5kZXIgZGlzYWJsZWQuXG4gKiAtIFRoZSB3b3Jrc3BhY2UgcGF0aCBjb21lcyBmcm9tIHRoZSBzZXNzaW9uIHN1bW1hcnkncyBgY3dkYCAodGhlIGhvc3RcbiAqICAgYWx3YXlzIGhhcyBpdCk7IHRoZSBjb250cm9sIGhpZGVzIGl0c2VsZiB3aGVuIGEgc2Vzc2lvbiBoYXMgbm9uZS5cbiAqIC0gQWxsIGxhdW5jaGluZyBoYXBwZW5zIHNlcnZlci1zaWRlIHRocm91Z2ggdGhlIHBsdWdpbidzIEhUVFAgcm91dGU7IHRoZVxuICogICBicm93c2VyIG5ldmVyIG5lZWRzIHNoZWxsIGFjY2Vzcy5cbiAqL1xuaW1wb3J0IHsgdXNlRWZmZWN0LCB1c2VNZW1vLCB1c2VSZWYsIHVzZVN0YXRlIH0gZnJvbSAncmVhY3QnXG5pbXBvcnQgdHlwZSB7IENvbnRleHQgYXMgQ2xpZW50Q29udGV4dCB9IGZyb20gJ0BkZWVwc2Vlay1haS9jb3JkaXMnXG5pbXBvcnQgdHlwZSB7IFNlc3Npb25MaXN0U3RhdGUgfSBmcm9tICdAZGVlcHNlZWstYWkvZHNoLWFwaS1zZXNzaW9uLWNvbnRyb2xsZXIvY2xpZW50J1xuaW1wb3J0IHR5cGUge30gZnJvbSAnQGRlZXBzZWVrLWFpL2RzaC1jbGllbnQtdWktc2Vzc2lvbi9jbGllbnQnXG5pbXBvcnQgdHlwZSB7fSBmcm9tICdAZGVlcHNlZWstYWkvZHNoLWNsaWVudC11aS1yZW5kZXJlci9jbGllbnQnXG5pbXBvcnQgdHlwZSB7IFByb3BzTG9jYWxlLCBQcm9wc1J1bnRpbWUsIFNuYXBzaG90U2VsZWN0b3JIb29rIH0gZnJvbSAnQGRlZXBzZWVrLWFpL2RzaC1jbGllbnQtdWktc2xvdHMnXG4vLyBUeXBlLW9ubHkgaW1wb3J0cyBwdWxsaW5nIHRoZSBoZWFkZXItYWN0aW9uIHNsb3QgY29udHJhY3QgYW5kIHRoZVxuLy8gc2Vzc2lvbi9nbG9iYWwgc3RhbmRhcmQta2l0IG1lbWJlcnMgaW50byB0aGlzIHByb2dyYW0uXG5pbXBvcnQgdHlwZSB7fSBmcm9tICdAZGVlcHNlZWstYWkvZHNoLWNsaWVudC11aS1jb252ZXJzYXRpb24vY2xpZW50J1xuaW1wb3J0IHR5cGUge30gZnJvbSAnQGRlZXBzZWVrLWFpL2RzaC1jbGllbnQtbG9jYWxlL2NsaWVudCdcbmltcG9ydCB0eXBlIHsgRWRpdG9yQ2F0YWxvZ1Jlc3BvbnNlLCBPcGVuUmVzcG9uc2UgfSBmcm9tICcuLi9zaGFyZWQvdHlwZXMudHMnXG5cbmV4cG9ydCBjb25zdCBuYW1lID0gJ29wZW4tZWRpdG9yJ1xuXG4vKiogUmVxdWlyZWQgY2xpZW50IHNlcnZpY2VzIChmaWJlciBpbmplY3QgXHUyMDE0IHdhaXRzIGZvciBzZXNzaW9ucy9zbG90cy9sb2NhbGUpLiAqL1xuZXhwb3J0IGNvbnN0IGluamVjdCA9IFsnc2Vzc2lvbnMnLCAnc2xvdHMnLCAnbG9jYWxlJ11cblxuY29uc3QgTE9DQUxFX05TID0gJ29wZW4tZWRpdG9yJ1xuY29uc3QgQ0FUQUxPR19VUkwgPSAnb3Blbi1lZGl0b3IvZWRpdG9ycydcbmNvbnN0IE9QRU5fVVJMID0gJ29wZW4tZWRpdG9yL29wZW4nXG5jb25zdCBTVFlMRV9UQUcgPSAnZHNoLXBsdWdpbi1vcGVuLWVkaXRvci9hY3Rpb24uY3NzJ1xuXG4vKipcbiAqIENvbnRyb2wgc3R5bGVzLiBJbmplY3RlZCBvbmNlIHBlciBtYXRlcmlhbGl6YXRpb24gd2l0aCB0aGUgbG9hZGVyJ3NcbiAqIGBkYXRhLXBsdWdpbi1jc3NgIGNvbnRyYWN0IHNvIHRoZSBjbGllbnQgSE1SIGRyaXZlciBjYW4gaW52ZW50b3J5L3JlbW92ZSBpdC5cbiAqIFBhbGV0dGUgY29tZXMgZnJvbSBEU0gncyAtLWRzdy0qIGRlc2lnbiB0b2tlbnMsIG1pcnJvcmluZyB0aGUgaW4tdHJlZVxuICogaGVhZGVyIGFjdGlvbnMgKGpvYnMgLyBzdWJhZ2VudCBjYXRhbG9nKS5cbiAqL1xuY29uc3QgQUNUSU9OX0NTUyA9IGBcbi5kc29lLXJvb3R7cG9zaXRpb246cmVsYXRpdmU7ZGlzcGxheTppbmxpbmUtZmxleDthbGlnbi1pdGVtczpjZW50ZXJ9XG4uZHNvZS10cmlnZ2Vye21pbi1oZWlnaHQ6MjhweDtjb2xvcjp2YXIoLS1kc3ctYWxpYXMtbGFiZWwtdGVydGlhcnkpO2N1cnNvcjpwb2ludGVyO2JhY2tncm91bmQ6MCAwO2JvcmRlcjowO2JvcmRlci1yYWRpdXM6NnB4O2FsaWduLWl0ZW1zOmNlbnRlcjtnYXA6NHB4O3BhZGRpbmc6M3B4IDZweDtmb250OmluaGVyaXQ7Zm9udC1zaXplOjEycHg7bGluZS1oZWlnaHQ6MThweDtkaXNwbGF5OmlubGluZS1mbGV4fVxuLmRzb2UtdHJpZ2dlcjpob3ZlciwuZHNvZS10cmlnZ2VyOmZvY3VzLXZpc2libGV7Y29sb3I6dmFyKC0tZHN3LWFsaWFzLWxhYmVsLXNlY29uZGFyeSl9XG4uZHNvZS10cmlnZ2VyW2Rpc2FibGVkXXtjdXJzb3I6ZGVmYXVsdDtvcGFjaXR5Oi41NX1cbi5kc29lLXRyaWdnZXItbWFpbntwYWRkaW5nLXJpZ2h0OjJweH1cbi5kc29lLWNhcmV0e2Rpc3BsYXk6aW5saW5lLWZsZXg7YWxpZ24taXRlbXM6Y2VudGVyO3BhZGRpbmc6MCAycHh9XG4uZHNvZS1jYXJldCBzdmd7dHJhbnNpdGlvbjp0cmFuc2Zvcm0gLjEyc31cbi5kc29lLWNhcmV0LW9wZW4gc3Zne3RyYW5zZm9ybTpyb3RhdGUoMTgwZGVnKX1cbi5kc29lLWxhYmVse21hcmdpbi1sZWZ0OjJweH1cbi5kc29lLW1lbnV7ei1pbmRleDoxMDA7Ym94LXNpemluZzpib3JkZXItYm94O2JvcmRlcjoxcHggc29saWQgdmFyKC0tZHN3LWFsaWFzLWJvcmRlci1sMik7YmFja2dyb3VuZDp2YXIoLS1kc3ctc3BlY2lmaWMtbWVudSk7bWluLXdpZHRoOjIxMHB4O21heC13aWR0aDptaW4oMzIwcHgsY2FsYygxMDB2dyAtIDMycHgpKTtib3gtc2hhZG93OnZhcigtLWRzdy1zaGFkb3ctbHYzKTtib3JkZXItcmFkaXVzOjEycHg7ZmxleC1kaXJlY3Rpb246Y29sdW1uO2dhcDoxcHg7bWFyZ2luOjA7cGFkZGluZzo0cHg7bGlzdC1zdHlsZTpub25lO2Rpc3BsYXk6ZmxleDtwb3NpdGlvbjphYnNvbHV0ZTt0b3A6Y2FsYygxMDAlICsgNXB4KTtsZWZ0OjB9XG4uZHNvZS1oZWFke2NvbG9yOnZhcigtLWRzdy1hbGlhcy1sYWJlbC10ZXJ0aWFyeSk7Zm9udC1zaXplOjExcHg7bGluZS1oZWlnaHQ6MTZweDtwYWRkaW5nOjVweCA4cHggNHB4fVxuLmRzb2UtcGF0aHtjb2xvcjp2YXIoLS1kc3ctYWxpYXMtbGFiZWwtc2Vjb25kYXJ5KTtmb250LWZhbWlseTp2YXIoLS1kc3ctZm9udC1tb25vKTtmb250LXNpemU6MTFweDtsaW5lLWhlaWdodDoxNnB4O3doaXRlLXNwYWNlOm5vd3JhcDt0ZXh0LW92ZXJmbG93OmVsbGlwc2lzO3BhZGRpbmc6MCA4cHggNnB4O21heC13aWR0aDoyODBweDtvdmVyZmxvdzpoaWRkZW59XG4uZHNvZS1pdGVte2JveC1zaXppbmc6Ym9yZGVyLWJveDt3aWR0aDoxMDAlO21pbi1oZWlnaHQ6MzJweDtjb2xvcjp2YXIoLS1kc3ctYWxpYXMtbGFiZWwtcHJpbWFyeSk7Ym9yZGVyLXJhZGl1czo4cHg7YWxpZ24taXRlbXM6Y2VudGVyO2dhcDo4cHg7cGFkZGluZzo2cHggOHB4O2ZvbnQ6aW5oZXJpdDtmb250LXNpemU6MTNweDtsaW5lLWhlaWdodDoxOHB4O2N1cnNvcjpwb2ludGVyO2JhY2tncm91bmQ6MCAwO2JvcmRlcjowO3RleHQtYWxpZ246bGVmdDtkaXNwbGF5OmZsZXh9XG4uZHNvZS1pdGVtOmhvdmVyOm5vdCg6ZGlzYWJsZWQpe2JhY2tncm91bmQ6dmFyKC0tZHN3LWFsaWFzLWludGVyYWN0aXZlLWJnLWhvdmVyKX1cbi5kc29lLWl0ZW06ZGlzYWJsZWR7Y29sb3I6dmFyKC0tZHN3LWFsaWFzLWxhYmVsLXRlcnRpYXJ5KTtjdXJzb3I6ZGVmYXVsdDtvcGFjaXR5Oi41NX1cbi5kc29lLWl0ZW0tbGFiZWx7ZmxleDoxO21pbi13aWR0aDowO3doaXRlLXNwYWNlOm5vd3JhcDt0ZXh0LW92ZXJmbG93OmVsbGlwc2lzO292ZXJmbG93OmhpZGRlbn1cbi5kc29lLWl0ZW0tbWFya3tmbGV4Om5vbmU7ZGlzcGxheTppbmxpbmUtZmxleDthbGlnbi1pdGVtczpjZW50ZXJ9XG4uZHNvZS1pdGVtLW1pc3Npbmd7ZmxleDpub25lO2NvbG9yOnZhcigtLWRzdy1hbGlhcy1sYWJlbC10ZXJ0aWFyeSk7Zm9udC1zaXplOjExcHh9XG4uZHNvZS1zZXB7aGVpZ2h0OjFweDtiYWNrZ3JvdW5kOnZhcigtLWRzdy1hbGlhcy1ib3JkZXItbDEpO21hcmdpbjo0cHggOHB4O2ZsZXg6bm9uZX1cbi5kc29lLW5vdGljZXtib3gtc2l6aW5nOmJvcmRlci1ib3g7d2lkdGg6MTAwJTtib3JkZXItcmFkaXVzOjhweDthbGlnbi1pdGVtczpjZW50ZXI7Z2FwOjZweDtwYWRkaW5nOjZweCA4cHg7Zm9udC1zaXplOjEycHg7bGluZS1oZWlnaHQ6MTZweDtkaXNwbGF5OmZsZXh9XG4uZHNvZS1ub3RpY2Utb2t7Y29sb3I6dmFyKC0tZHN3LWFsaWFzLXN0YXRlLXN1Y2Nlc3MtcHJpbWFyeSl9XG4uZHNvZS1ub3RpY2UtZXJyb3J7Y29sb3I6dmFyKC0tZHN3LWFsaWFzLXN0YXRlLWVycm9yLXByaW1hcnkpfVxuLmRzb2Utc3Bpbm5lcntmbGV4Om5vbmU7d2lkdGg6MTJweDtoZWlnaHQ6MTJweDtib3JkZXItcmFkaXVzOjUwJTtib3JkZXI6MnB4IHNvbGlkIHZhcigtLWRzdy1hbGlhcy1ib3JkZXItbDIpO2JvcmRlci10b3AtY29sb3I6dmFyKC0tZHN3LWFsaWFzLWxhYmVsLXNlY29uZGFyeSk7YW5pbWF0aW9uOmRzb2Utc3BpbiAuOHMgbGluZWFyIGluZmluaXRlfVxuQGtleWZyYW1lcyBkc29lLXNwaW57dG97dHJhbnNmb3JtOnJvdGF0ZSgzNjBkZWcpfX1cbmBcbmlmICh0eXBlb2YgZG9jdW1lbnQgIT09ICd1bmRlZmluZWQnICYmIGRvY3VtZW50LnF1ZXJ5U2VsZWN0b3IoYHN0eWxlW2RhdGEtcGx1Z2luLWNzcz0ke0pTT04uc3RyaW5naWZ5KFNUWUxFX1RBRyl9XWApID09PSBudWxsKSB7XG4gIGNvbnN0IHRhZyA9IGRvY3VtZW50LmNyZWF0ZUVsZW1lbnQoJ3N0eWxlJylcbiAgdGFnLmRhdGFzZXQucGx1Z2luID0gJ2RzaC1wbHVnaW4tb3Blbi1lZGl0b3InXG4gIHRhZy5kYXRhc2V0LnBsdWdpbkNzcyA9IFNUWUxFX1RBR1xuICB0YWcudGV4dENvbnRlbnQgPSBBQ1RJT05fQ1NTXG4gIGRvY3VtZW50LmhlYWQuYXBwZW5kQ2hpbGQodGFnKVxufVxuXG4vKiogU2ltcGxpZmllZCBDaGluZXNlIGRpY3Rpb25hcnkgKGtleS1zZXQgc291cmNlIG9mIHRydXRoKS4gKi9cbmNvbnN0IHpoID0ge1xuICAnYnV0dG9uLmxhYmVsJzogJ1x1NTcyOFx1N0YxNlx1OEY5MVx1NTY2OFx1NEUyRFx1NjI1M1x1NUYwMCcsXG4gICdidXR0b24uYXJpYSc6ICdcdTU3MjhcdTdGMTZcdThGOTFcdTU2NjhcdTRFMkRcdTYyNTNcdTVGMDBcdTVGNTNcdTUyNERcdTk4NzlcdTc2RUVcdUZGMDhcdTcwQjlcdTUxRkJcdTYyNTNcdTVGMDBcdTlFRDhcdThCQTRcdTdGMTZcdThGOTFcdTU2NjhcdUZGMENcdTcwQjlcdTUxRkJcdTdCQURcdTU5MzRcdTkwMDlcdTYyRTlcdTdGMTZcdThGOTFcdTU2NjhcdUZGMDknLFxuICAnbWVudS50aXRsZSc6ICdcdTYyNTNcdTVGMDBcdTVGNTNcdTUyNERcdTk4NzlcdTc2RUUnLFxuICAnbWVudS5vcGVuRGVmYXVsdCc6ICdcdTc1MjhcdTlFRDhcdThCQTRcdTdGMTZcdThGOTFcdTU2NjhcdTYyNTNcdTVGMDAnLFxuICAnbm90aWNlLm9wZW5lZCc6ICdcdTVERjJcdTc1Mjgge25hbWV9IFx1NjI1M1x1NUYwMCcsXG4gICdub3RpY2UuZmFpbGVkJzogJ1x1NjI1M1x1NUYwMFx1NTkzMVx1OEQyNScsXG4gICdub3RpY2UuZWRpdG9yTWlzc2luZyc6ICdcdTY3MkFcdTYyN0VcdTUyMzAge25hbWV9XHVGRjBDXHU4QkY3XHU2OEMwXHU2N0U1XHU2NjJGXHU1NDI2XHU1Qjg5XHU4OEM1XHU1RTc2XHU1MkEwXHU1MTY1IFBBVEgnLFxuICAnbm90aWNlLm5vUGF0aCc6ICdcdTVGNTNcdTUyNERcdTRGMUFcdThCRERcdTZDQTFcdTY3MDlcdTk4NzlcdTc2RUVcdTc2RUVcdTVGNTUnLFxuICAnbm90aWNlLmJ1c3knOiAnXHU2QjYzXHU1NzI4XHU2MjUzXHU1RjAwXHUyMDI2JyxcbiAgJ3N0YXR1cy5taXNzaW5nJzogJ1x1NjcyQVx1NUI4OVx1ODhDNScsXG4gICdzdGF0dXMuZGVmYXVsdCc6ICdcdTlFRDhcdThCQTQnLFxufSBhcyBjb25zdFxuXG4vKiogRW5nbGlzaCBkaWN0aW9uYXJ5LCBjaGVja2VkIGNvbXBsZXRlIGFnYWluc3QgdGhlIHpoIGtleSBzZXQuICovXG5jb25zdCBlbjogUmVjb3JkPGtleW9mIHR5cGVvZiB6aCwgc3RyaW5nPiA9IHtcbiAgJ2J1dHRvbi5sYWJlbCc6ICdPcGVuIGluIGVkaXRvcicsXG4gICdidXR0b24uYXJpYSc6ICdPcGVuIHRoZSBjdXJyZW50IHByb2plY3QgaW4gYW4gZWRpdG9yIChjbGljayB0byBvcGVuIHRoZSBkZWZhdWx0IGVkaXRvciwgY2xpY2sgdGhlIGFycm93IHRvIGNob29zZSknLFxuICAnbWVudS50aXRsZSc6ICdPcGVuIGN1cnJlbnQgcHJvamVjdCcsXG4gICdtZW51Lm9wZW5EZWZhdWx0JzogJ09wZW4gd2l0aCBkZWZhdWx0IGVkaXRvcicsXG4gICdub3RpY2Uub3BlbmVkJzogJ09wZW5lZCB3aXRoIHtuYW1lfScsXG4gICdub3RpY2UuZmFpbGVkJzogJ0ZhaWxlZCB0byBvcGVuJyxcbiAgJ25vdGljZS5lZGl0b3JNaXNzaW5nJzogJ3tuYW1lfSBub3QgZm91bmQgXHUyMDE0IGlzIGl0IGluc3RhbGxlZCBhbmQgb24gUEFUSD8nLFxuICAnbm90aWNlLm5vUGF0aCc6ICdUaGlzIHNlc3Npb24gaGFzIG5vIHByb2plY3QgZGlyZWN0b3J5JyxcbiAgJ25vdGljZS5idXN5JzogJ09wZW5pbmdcdTIwMjYnLFxuICAnc3RhdHVzLm1pc3NpbmcnOiAnbm90IGluc3RhbGxlZCcsXG4gICdzdGF0dXMuZGVmYXVsdCc6ICdkZWZhdWx0Jyxcbn1cblxudHlwZSBPcGVuRWRpdG9yQWN0aW9uUHJvcHMgPSBQcm9wc1J1bnRpbWU8J2NvbnZlcnNhdGlvbi5zZXNzaW9uLmhlYWRlci5hY3Rpb25zJz4gJiBQcm9wc0xvY2FsZTwnb3Blbi1lZGl0b3InPlxuXG5pbnRlcmZhY2UgTm90aWNlIHtcbiAga2luZDogJ29rJyB8ICdlcnJvcidcbiAgdGV4dDogc3RyaW5nXG59XG5cbi8qKiBGb2xkZXItb3BlbiBpY29uIChsdWNpZGUpLiAqL1xuZnVuY3Rpb24gSWNvbkZvbGRlck9wZW4oKSB7XG4gIHJldHVybiAoXG4gICAgPHN2ZyB3aWR0aD1cIjE0XCIgaGVpZ2h0PVwiMTRcIiB2aWV3Qm94PVwiMCAwIDI0IDI0XCIgZmlsbD1cIm5vbmVcIiBzdHJva2U9XCJjdXJyZW50Q29sb3JcIiBzdHJva2VXaWR0aD1cIjJcIiBzdHJva2VMaW5lY2FwPVwicm91bmRcIiBzdHJva2VMaW5lam9pbj1cInJvdW5kXCIgYXJpYS1oaWRkZW49XCJ0cnVlXCI+XG4gICAgICA8cGF0aCBkPVwibTYgMTQgMS41LTIuOUEyIDIgMCAwIDEgOS4yNCAxMEgyMGEyIDIgMCAwIDEgMS45NCAyLjVsLTEuNTQgNmEyIDIgMCAwIDEtMS45NSAxLjVINGEyIDIgMCAwIDEtMi0yVjVhMiAyIDAgMCAxIDItMmgzLjlhMiAyIDAgMCAxIDEuNjkuOWwuODEgMS4yYTIgMiAwIDAgMCAxLjY3LjlIMThhMiAyIDAgMCAxIDIgMnYyXCIgLz5cbiAgICA8L3N2Zz5cbiAgKVxufVxuXG4vKiogQ2hldnJvbi1kb3duIGljb24gKGx1Y2lkZSkuICovXG5mdW5jdGlvbiBJY29uQ2hldnJvbkRvd24oKSB7XG4gIHJldHVybiAoXG4gICAgPHN2ZyB3aWR0aD1cIjEyXCIgaGVpZ2h0PVwiMTJcIiB2aWV3Qm94PVwiMCAwIDI0IDI0XCIgZmlsbD1cIm5vbmVcIiBzdHJva2U9XCJjdXJyZW50Q29sb3JcIiBzdHJva2VXaWR0aD1cIjJcIiBzdHJva2VMaW5lY2FwPVwicm91bmRcIiBzdHJva2VMaW5lam9pbj1cInJvdW5kXCIgYXJpYS1oaWRkZW49XCJ0cnVlXCI+XG4gICAgICA8cGF0aCBkPVwibTYgOSA2IDYgNi02XCIgLz5cbiAgICA8L3N2Zz5cbiAgKVxufVxuXG4vKiogQ2hlY2sgaWNvbiAobHVjaWRlKS4gKi9cbmZ1bmN0aW9uIEljb25DaGVjaygpIHtcbiAgcmV0dXJuIChcbiAgICA8c3ZnIHdpZHRoPVwiMTJcIiBoZWlnaHQ9XCIxMlwiIHZpZXdCb3g9XCIwIDAgMjQgMjRcIiBmaWxsPVwibm9uZVwiIHN0cm9rZT1cImN1cnJlbnRDb2xvclwiIHN0cm9rZVdpZHRoPVwiMi41XCIgc3Ryb2tlTGluZWNhcD1cInJvdW5kXCIgc3Ryb2tlTGluZWpvaW49XCJyb3VuZFwiIGFyaWEtaGlkZGVuPVwidHJ1ZVwiPlxuICAgICAgPHBhdGggZD1cIk0yMCA2IDkgMTdsLTUtNVwiIC8+XG4gICAgPC9zdmc+XG4gIClcbn1cblxuLyoqXG4gKiBTZXNzaW9uLWhlYWRlciBhY3Rpb246IG9wZW4gdGhlIHNlc3Npb24ncyB3b3Jrc3BhY2UgaW4gYW4gZWRpdG9yLlxuICogUmVuZGVycyBub3RoaW5nIHdoaWxlIHRoZSBzZXNzaW9uIGhhcyBubyBgY3dkYCAobm8gd29ya3NwYWNlKS5cbiAqL1xuZnVuY3Rpb24gT3BlbkVkaXRvckFjdGlvbih7IHNlc3Npb25JZCwgdXNlU2Vzc2lvbnMsIHQgfTogT3BlbkVkaXRvckFjdGlvblByb3BzKSB7XG4gIGNvbnN0IGN3ZCA9IHVzZVNlc3Npb25zKChzOiBTZXNzaW9uTGlzdFN0YXRlKSA9PiBzLmJ5SWRbc2Vzc2lvbklkXT8uY3dkKVxuICBjb25zdCBbb3Blbiwgc2V0T3Blbl0gPSB1c2VTdGF0ZShmYWxzZSlcbiAgY29uc3QgW2NhdGFsb2csIHNldENhdGFsb2ddID0gdXNlU3RhdGU8RWRpdG9yQ2F0YWxvZ1Jlc3BvbnNlIHwgbnVsbD4obnVsbClcbiAgY29uc3QgW2J1c3lJZCwgc2V0QnVzeUlkXSA9IHVzZVN0YXRlPHN0cmluZyB8IG51bGw+KG51bGwpXG4gIGNvbnN0IFtub3RpY2UsIHNldE5vdGljZV0gPSB1c2VTdGF0ZTxOb3RpY2UgfCBudWxsPihudWxsKVxuICBjb25zdCByb290UmVmID0gdXNlUmVmPEhUTUxEaXZFbGVtZW50PihudWxsKVxuICBjb25zdCB0cmlnZ2VyUmVmID0gdXNlUmVmPEhUTUxCdXR0b25FbGVtZW50PihudWxsKVxuICBjb25zdCBub3RpY2VUaW1lciA9IHVzZVJlZjxSZXR1cm5UeXBlPHR5cGVvZiBzZXRUaW1lb3V0PiB8IHVuZGVmaW5lZD4odW5kZWZpbmVkKVxuXG4gIC8vIExvYWQgdGhlIGhvc3Qtc2lkZSBlZGl0b3IgY2F0YWxvZyBvbmNlIChsYWJlbHMgKyBhdmFpbGFiaWxpdHkpLlxuICB1c2VFZmZlY3QoKCkgPT4ge1xuICAgIGxldCBhbGl2ZSA9IHRydWVcbiAgICB2b2lkIGZldGNoKENBVEFMT0dfVVJMLCB7IGhlYWRlcnM6IHsgYWNjZXB0OiAnYXBwbGljYXRpb24vanNvbicgfSB9KVxuICAgICAgLnRoZW4oKHJlcykgPT4gKHJlcy5vayA/IChyZXMuanNvbigpIGFzIFByb21pc2U8RWRpdG9yQ2F0YWxvZ1Jlc3BvbnNlPikgOiBudWxsKSlcbiAgICAgIC50aGVuKChkYXRhKSA9PiB7XG4gICAgICAgIGlmIChhbGl2ZSAmJiBkYXRhKSBzZXRDYXRhbG9nKGRhdGEpXG4gICAgICB9KVxuICAgICAgLmNhdGNoKCgpID0+IHtcbiAgICAgICAgLy8gY2F0YWxvZyBpcyBhIG5pY2V0eSBcdTIwMTQgdGhlIG9wZW4gcm91dGUgdmFsaWRhdGVzIGFueXdheVxuICAgICAgfSlcbiAgICByZXR1cm4gKCkgPT4ge1xuICAgICAgYWxpdmUgPSBmYWxzZVxuICAgIH1cbiAgfSwgW10pXG5cbiAgLy8gQ2xvc2Ugb24gb3V0c2lkZSBwb2ludGVyIGFuZCBFc2NhcGUsIGxpa2UgdGhlIG90aGVyIGhlYWRlciBwb3BvdmVycy5cbiAgdXNlRWZmZWN0KCgpID0+IHtcbiAgICBpZiAoIW9wZW4pIHJldHVyblxuICAgIGNvbnN0IGNsb3NlT3V0c2lkZSA9IChldmVudDogUG9pbnRlckV2ZW50KSA9PiB7XG4gICAgICBpZiAoZXZlbnQudGFyZ2V0IGluc3RhbmNlb2YgTm9kZSAmJiAhcm9vdFJlZi5jdXJyZW50Py5jb250YWlucyhldmVudC50YXJnZXQpKSBzZXRPcGVuKGZhbHNlKVxuICAgIH1cbiAgICBjb25zdCBjbG9zZU9uS2V5ID0gKGV2ZW50OiBLZXlib2FyZEV2ZW50KSA9PiB7XG4gICAgICBpZiAoZXZlbnQua2V5ID09PSAnRXNjYXBlJykge1xuICAgICAgICBzZXRPcGVuKGZhbHNlKVxuICAgICAgICB0cmlnZ2VyUmVmLmN1cnJlbnQ/LmZvY3VzKClcbiAgICAgIH1cbiAgICB9XG4gICAgZG9jdW1lbnQuYWRkRXZlbnRMaXN0ZW5lcigncG9pbnRlcmRvd24nLCBjbG9zZU91dHNpZGUpXG4gICAgZG9jdW1lbnQuYWRkRXZlbnRMaXN0ZW5lcigna2V5ZG93bicsIGNsb3NlT25LZXkpXG4gICAgcmV0dXJuICgpID0+IHtcbiAgICAgIGRvY3VtZW50LnJlbW92ZUV2ZW50TGlzdGVuZXIoJ3BvaW50ZXJkb3duJywgY2xvc2VPdXRzaWRlKVxuICAgICAgZG9jdW1lbnQucmVtb3ZlRXZlbnRMaXN0ZW5lcigna2V5ZG93bicsIGNsb3NlT25LZXkpXG4gICAgfVxuICB9LCBbb3Blbl0pXG5cbiAgLy8gQXV0by1kaXNtaXNzIHRyYW5zaWVudCBub3RpY2VzLlxuICB1c2VFZmZlY3QoKCkgPT4ge1xuICAgIGlmICghbm90aWNlKSByZXR1cm5cbiAgICBub3RpY2VUaW1lci5jdXJyZW50ID0gc2V0VGltZW91dCgoKSA9PiBzZXROb3RpY2UobnVsbCksIDMwMDApXG4gICAgcmV0dXJuICgpID0+IGNsZWFyVGltZW91dChub3RpY2VUaW1lci5jdXJyZW50KVxuICB9LCBbbm90aWNlXSlcblxuICBjb25zdCBsYWJlbE9mID0gKGlkOiBzdHJpbmcpID0+IGNhdGFsb2c/LmVkaXRvcnMuZmluZCgoZSkgPT4gZS5pZCA9PT0gaWQpPy5sYWJlbCA/PyBpZFxuICBjb25zdCBkZWZhdWx0RWRpdG9yID0gY2F0YWxvZz8uZGVmYXVsdFxuICBjb25zdCBkZWZhdWx0TGFiZWwgPSBkZWZhdWx0RWRpdG9yID8gbGFiZWxPZihkZWZhdWx0RWRpdG9yKSA6ICcnXG5cbiAgY29uc3Qgb3BlbkVkaXRvciA9IGFzeW5jIChlZGl0b3I6IHN0cmluZykgPT4ge1xuICAgIGlmICghY3dkKSB7XG4gICAgICBzZXROb3RpY2UoeyBraW5kOiAnZXJyb3InLCB0ZXh0OiB0KCdub3RpY2Uubm9QYXRoJykgfSlcbiAgICAgIHJldHVyblxuICAgIH1cbiAgICBzZXRCdXN5SWQoZWRpdG9yKVxuICAgIHNldE5vdGljZShudWxsKVxuICAgIHRyeSB7XG4gICAgICBjb25zdCByZXMgPSBhd2FpdCBmZXRjaChPUEVOX1VSTCwge1xuICAgICAgICBtZXRob2Q6ICdQT1NUJyxcbiAgICAgICAgaGVhZGVyczogeyAnY29udGVudC10eXBlJzogJ2FwcGxpY2F0aW9uL2pzb24nIH0sXG4gICAgICAgIGJvZHk6IEpTT04uc3RyaW5naWZ5KHsgZWRpdG9yLCBwYXRoOiBjd2QgfSksXG4gICAgICB9KVxuICAgICAgY29uc3QgZGF0YSA9IChhd2FpdCByZXMuanNvbigpLmNhdGNoKCgpID0+IG51bGwpKSBhcyBPcGVuUmVzcG9uc2UgfCBudWxsXG4gICAgICBpZiAocmVzLm9rICYmIGRhdGE/Lm9rKSB7XG4gICAgICAgIHNldE5vdGljZSh7IGtpbmQ6ICdvaycsIHRleHQ6IHQoJ25vdGljZS5vcGVuZWQnLCB7IG5hbWU6IGRhdGEubGFiZWwgfSkgfSlcbiAgICAgIH0gZWxzZSBpZiAoZGF0YSAmJiAhZGF0YS5vayAmJiBkYXRhLmNvZGUgPT09ICdlZGl0b3Itbm90LWZvdW5kJykge1xuICAgICAgICBjb25zdCBuYW1lID0gZGF0YS5lcnJvcj8ubWF0Y2goL14oLis/KSBpcyBub3QgaW5zdGFsbGVkLyk/LlsxXSA/PyBlZGl0b3JcbiAgICAgICAgc2V0Tm90aWNlKHsga2luZDogJ2Vycm9yJywgdGV4dDogdCgnbm90aWNlLmVkaXRvck1pc3NpbmcnLCB7IG5hbWUgfSkgfSlcbiAgICAgIH0gZWxzZSB7XG4gICAgICAgIHNldE5vdGljZSh7IGtpbmQ6ICdlcnJvcicsIHRleHQ6IGRhdGEgJiYgIWRhdGEub2sgPyBkYXRhLmVycm9yIDogdCgnbm90aWNlLmZhaWxlZCcpIH0pXG4gICAgICB9XG4gICAgfSBjYXRjaCB7XG4gICAgICBzZXROb3RpY2UoeyBraW5kOiAnZXJyb3InLCB0ZXh0OiB0KCdub3RpY2UuZmFpbGVkJykgfSlcbiAgICB9IGZpbmFsbHkge1xuICAgICAgc2V0QnVzeUlkKG51bGwpXG4gICAgICBzZXRPcGVuKGZhbHNlKVxuICAgIH1cbiAgfVxuXG4gIGNvbnN0IGVkaXRvcnMgPSB1c2VNZW1vKCgpID0+IGNhdGFsb2c/LmVkaXRvcnMgPz8gW10sIFtjYXRhbG9nXSlcbiAgaWYgKCFjd2QpIHJldHVybiBudWxsXG5cbiAgY29uc3QgYnVzeSA9IGJ1c3lJZCAhPT0gbnVsbFxuXG4gIHJldHVybiAoXG4gICAgPGRpdiByZWY9e3Jvb3RSZWZ9IGNsYXNzTmFtZT1cImRzb2Utcm9vdFwiPlxuICAgICAgPGJ1dHRvblxuICAgICAgICByZWY9e3RyaWdnZXJSZWZ9XG4gICAgICAgIHR5cGU9XCJidXR0b25cIlxuICAgICAgICBjbGFzc05hbWU9XCJkc29lLXRyaWdnZXJcIlxuICAgICAgICBhcmlhLWxhYmVsPXt0KCdidXR0b24uYXJpYScpfVxuICAgICAgICBkaXNhYmxlZD17YnVzeX1cbiAgICAgICAgb25DbGljaz17KCkgPT4ge1xuICAgICAgICAgIGlmIChkZWZhdWx0RWRpdG9yKSB2b2lkIG9wZW5FZGl0b3IoZGVmYXVsdEVkaXRvcilcbiAgICAgICAgICBlbHNlIHNldE9wZW4oKHYpID0+ICF2KVxuICAgICAgICB9fVxuICAgICAgPlxuICAgICAgICB7YnVzeSA/IDxzcGFuIGNsYXNzTmFtZT1cImRzb2Utc3Bpbm5lclwiIGFyaWEtaGlkZGVuPVwidHJ1ZVwiIC8+IDogPEljb25Gb2xkZXJPcGVuIC8+fVxuICAgICAgICA8c3BhbiBjbGFzc05hbWU9XCJkc29lLWxhYmVsXCI+e2J1c3kgPyB0KCdub3RpY2UuYnVzeScpIDogZGVmYXVsdExhYmVsIHx8IHQoJ2J1dHRvbi5sYWJlbCcpfTwvc3Bhbj5cbiAgICAgIDwvYnV0dG9uPlxuICAgICAgPGJ1dHRvblxuICAgICAgICB0eXBlPVwiYnV0dG9uXCJcbiAgICAgICAgY2xhc3NOYW1lPXtgZHNvZS10cmlnZ2VyIGRzb2UtY2FyZXQke29wZW4gPyAnIGRzb2UtY2FyZXQtb3BlbicgOiAnJ31gfVxuICAgICAgICBhcmlhLWxhYmVsPXt0KCdtZW51LnRpdGxlJyl9XG4gICAgICAgIGFyaWEtZXhwYW5kZWQ9e29wZW59XG4gICAgICAgIGRpc2FibGVkPXtidXN5fVxuICAgICAgICBvbkNsaWNrPXsoKSA9PiBzZXRPcGVuKCh2KSA9PiAhdil9XG4gICAgICA+XG4gICAgICAgIDxJY29uQ2hldnJvbkRvd24gLz5cbiAgICAgIDwvYnV0dG9uPlxuICAgICAge29wZW4gPyAoXG4gICAgICAgIDx1bCBjbGFzc05hbWU9XCJkc29lLW1lbnVcIiByb2xlPVwibWVudVwiIGFyaWEtbGFiZWw9e3QoJ21lbnUudGl0bGUnKX0+XG4gICAgICAgICAgPGxpIGNsYXNzTmFtZT1cImRzb2UtaGVhZFwiIHJvbGU9XCJwcmVzZW50YXRpb25cIj57dCgnbWVudS50aXRsZScpfTwvbGk+XG4gICAgICAgICAgPGxpIGNsYXNzTmFtZT1cImRzb2UtcGF0aFwiIHJvbGU9XCJwcmVzZW50YXRpb25cIiB0aXRsZT17Y3dkfT57Y3dkfTwvbGk+XG4gICAgICAgICAge2VkaXRvcnMubWFwKChlZGl0b3IsIGluZGV4KSA9PiB7XG4gICAgICAgICAgICBjb25zdCBpc0RlZmF1bHQgPSBlZGl0b3IuaWQgPT09IGRlZmF1bHRFZGl0b3JcbiAgICAgICAgICAgIGNvbnN0IGlzRmlsZU1hbmFnZXIgPSBlZGl0b3IuaWQgPT09ICdleHBsb3JlcidcbiAgICAgICAgICAgIHJldHVybiAoXG4gICAgICAgICAgICAgIDxsaSBrZXk9e2VkaXRvci5pZH0gcm9sZT1cIm5vbmVcIj5cbiAgICAgICAgICAgICAgICB7aXNGaWxlTWFuYWdlciAmJiBpbmRleCA+IDAgPyA8ZGl2IGNsYXNzTmFtZT1cImRzb2Utc2VwXCIgcm9sZT1cInNlcGFyYXRvclwiIC8+IDogbnVsbH1cbiAgICAgICAgICAgICAgICA8YnV0dG9uXG4gICAgICAgICAgICAgICAgICB0eXBlPVwiYnV0dG9uXCJcbiAgICAgICAgICAgICAgICAgIHJvbGU9XCJtZW51aXRlbVwiXG4gICAgICAgICAgICAgICAgICBjbGFzc05hbWU9XCJkc29lLWl0ZW1cIlxuICAgICAgICAgICAgICAgICAgZGlzYWJsZWQ9eyFlZGl0b3IuYXZhaWxhYmxlfVxuICAgICAgICAgICAgICAgICAgb25DbGljaz17KCkgPT4gdm9pZCBvcGVuRWRpdG9yKGVkaXRvci5pZCl9XG4gICAgICAgICAgICAgICAgPlxuICAgICAgICAgICAgICAgICAgPHNwYW4gY2xhc3NOYW1lPVwiZHNvZS1pdGVtLW1hcmtcIj57aXNEZWZhdWx0ID8gPEljb25DaGVjayAvPiA6IG51bGx9PC9zcGFuPlxuICAgICAgICAgICAgICAgICAgPHNwYW4gY2xhc3NOYW1lPVwiZHNvZS1pdGVtLWxhYmVsXCI+e2VkaXRvci5sYWJlbH08L3NwYW4+XG4gICAgICAgICAgICAgICAgICB7IWVkaXRvci5hdmFpbGFibGUgPyAoXG4gICAgICAgICAgICAgICAgICAgIDxzcGFuIGNsYXNzTmFtZT1cImRzb2UtaXRlbS1taXNzaW5nXCI+e3QoJ3N0YXR1cy5taXNzaW5nJyl9PC9zcGFuPlxuICAgICAgICAgICAgICAgICAgKSA6IGlzRGVmYXVsdCA/IChcbiAgICAgICAgICAgICAgICAgICAgPHNwYW4gY2xhc3NOYW1lPVwiZHNvZS1pdGVtLW1pc3NpbmdcIj57dCgnc3RhdHVzLmRlZmF1bHQnKX08L3NwYW4+XG4gICAgICAgICAgICAgICAgICApIDogbnVsbH1cbiAgICAgICAgICAgICAgICA8L2J1dHRvbj5cbiAgICAgICAgICAgICAgPC9saT5cbiAgICAgICAgICAgIClcbiAgICAgICAgICB9KX1cbiAgICAgICAgICB7bm90aWNlID8gKFxuICAgICAgICAgICAgPGxpIGNsYXNzTmFtZT17YGRzb2Utbm90aWNlIGRzb2Utbm90aWNlLSR7bm90aWNlLmtpbmR9YH0gcm9sZT1cInN0YXR1c1wiPlxuICAgICAgICAgICAgICB7bm90aWNlLnRleHR9XG4gICAgICAgICAgICA8L2xpPlxuICAgICAgICAgICkgOiBudWxsfVxuICAgICAgICA8L3VsPlxuICAgICAgKSA6IG51bGx9XG4gICAgPC9kaXY+XG4gIClcbn1cblxuLyoqIENsaWVudCBwbHVnaW4gYm9keS4gKi9cbmV4cG9ydCBmdW5jdGlvbiBhcHBseShjdHg6IENsaWVudENvbnRleHQpOiB2b2lkIHtcbiAgY3R4LmVmZmVjdCgoKSA9PiBjdHgubG9jYWxlLnJlZ2lzdGVyKExPQ0FMRV9OUywgeyB6aCwgZW4gfSksICdvcGVuLWVkaXRvcjogbG9jYWxlIGRpY3Rpb25hcnknKVxuICBjdHguc2xvdHMuaW5qZWN0KCdjb252ZXJzYXRpb24uc2Vzc2lvbi5oZWFkZXIuYWN0aW9ucycsICgpID0+XG4gICAgY3R4LnNsb3RzLnJlZ2lzdGVyKFxuICAgICAge1xuICAgICAgICBuYW1lOiAnY29udmVyc2F0aW9uLnNlc3Npb24uaGVhZGVyLmFjdGlvbnMnLFxuICAgICAgICBpZDogJ29wZW4tZWRpdG9yJyxcbiAgICAgICAgb3JkZXI6IDYwLFxuICAgICAgICBsb2NhbGU6IExPQ0FMRV9OUyxcbiAgICAgIH0sXG4gICAgICBPcGVuRWRpdG9yQWN0aW9uLFxuICAgICksXG4gIClcbn1cbiJdLAogICJtYXBwaW5ncyI6ICI7Ozs7Ozs7Ozs7Ozs7Ozs7Ozs7O0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFnQkEsbUJBQXFEO0FBdUcvQztBQTNGQyxJQUFNLE9BQU87QUFHYixJQUFNLFNBQVMsQ0FBQyxZQUFZLFNBQVMsUUFBUTtBQUVwRCxJQUFNLFlBQVk7QUFDbEIsSUFBTSxjQUFjO0FBQ3BCLElBQU0sV0FBVztBQUNqQixJQUFNLFlBQVk7QUFRbEIsSUFBTSxhQUFhO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUFBQTtBQUFBO0FBQUE7QUEwQm5CLElBQUksT0FBTyxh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

		})(module, module.exports, require);
		return module.exports;
	}
});
