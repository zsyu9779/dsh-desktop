package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestIsPreinstalledPluginRoute(t *testing.T) {
	cases := []struct {
		path string
		want bool
	}{
		// diff-review host routes (git ops / file read-write / AI review).
		{"/diff-review/status", true},
		{"/diff-review/apply", true},
		{"/diff-review/apply-hunk", true},
		{"/diff-review/commit", true},
		{"/diff-review/push", true},
		{"/diff-review/history", true},
		{"/diff-review/commit-diff", true},
		{"/diff-review/comments", true},
		{"/diff-review/branches", true},
		{"/diff-review/review", true},
		{"/diff-review/pr", true},
		{"/diff-review/repos", true},
		{"/diff-review/files", true},
		// file-changes host routes (reveal any absolute path + changes).
		{"/api/file-changes/reveal", true},
		{"/api/file-changes/changes", true},

		// Not blocked: unrelated paths and prefix boundaries.
		{"/", false},
		{"/api/status", false},
		{"/api/session.list", false},
		{"/diff-review", false},      // no trailing slash, not the blocked prefix
		{"/api/file-changes", false}, // no trailing slash, not the blocked prefix
		{"/diff-reviewary/status", false},
		{"/api/file-changes-extra/reveal", false},
		{"/other/diff-review/status", false}, // not a path prefix
	}
	for _, c := range cases {
		if got := isPreinstalledPluginRoute(c.path); got != c.want {
			t.Errorf("isPreinstalledPluginRoute(%q) = %v, want %v", c.path, got, c.want)
		}
	}
}

func TestIsRemoteDeniedUpstreamRoute(t *testing.T) {
	cases := []struct {
		path  string
		query string
		want  bool
	}{
		// DSH 0.3.0 anonymous remote-connection entry points.
		{"/connect", "", true},
		{"/pairing/request", "", true},
		{"/pairing/status", "", true},
		{"/pairing/cancel", "", true},
		{"/pairing/client.js", "", true},
		{"/", "login=qr", true},
		{"/", "login=password", true},

		// Not blocked: static assets, the DSH UI root, the shell's own routes
		// and the shell's LAN pairing code flow.
		{"/", "", false},
		{"/", "pair=abc123", false},
		{"/assets/app.js", "", false},
		{"/pairing", "", false},
		{"/connect/extra", "", false},
		{"/api/session/list", "", false},
		{"/api/remote/account-pairing-proof", "", false},
	}
	for _, c := range cases {
		values := url.Values{}
		if c.query != "" {
			for _, part := range strings.Split(c.query, "&") {
				kv := strings.SplitN(part, "=", 2)
				values.Set(kv[0], kv[1])
			}
		}
		if got := isRemoteDeniedUpstreamRoute(c.path, values); got != c.want {
			t.Errorf("isRemoteDeniedUpstreamRoute(%q, %q) = %v, want %v", c.path, c.query, got, c.want)
		}
	}
}

func TestUpstreamRemoteConnectionRouteForbiddenOverRemote(t *testing.T) {
	m, base := newTestRemote(t)
	jwt := pairJWT(t, m, base)

	for _, path := range []string{
		"/connect",
		"/pairing/request",
		"/pairing/client.js",
		"/?login=qr",
	} {
		resp := authedReq(t, base, jwt, path)
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s status = %d, want 403", path, resp.StatusCode)
		}
	}

	// The DSH UI root without upstream login stays reachable.
	if resp := authedReq(t, base, jwt, "/"); resp.StatusCode != http.StatusOK {
		t.Fatalf("root status = %d, want 200", resp.StatusCode)
	}
}

func TestPreinstalledPluginRouteForbiddenOverRemote(t *testing.T) {
	m, base := newTestRemote(t)
	jwt := pairJWT(t, m, base)

	for _, path := range []string{
		"/diff-review/status",
		"/diff-review/files",
		"/api/file-changes/reveal",
		"/api/file-changes/changes",
	} {
		resp := authedReq(t, base, jwt, path)
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("%s status = %d, want 403", path, resp.StatusCode)
		}
	}

	// A paired request to an allowlisted route still passes through.
	resp := authedReq(t, base, jwt, "/api/session/list")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("non-plugin route status = %d, want 200", resp.StatusCode)
	}
}
