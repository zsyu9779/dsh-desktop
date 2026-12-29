package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestEmbeddedProxyBridgesStrictUpstreamAuthentication(t *testing.T) {
	const cookieName = "dsh-auth-test"
	var mu sync.Mutex
	var gotHost, gotOrigin string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") == "one-time" {
			http.SetCookie(w, &http.Cookie{
				Name:     cookieName,
				Value:    "session",
				Path:     "/",
				HttpOnly: true,
				SameSite: http.SameSiteStrictMode,
			})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		cookie, err := r.Cookie(cookieName)
		if err != nil || cookie.Value != "session" {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		gotHost = r.Host
		gotOrigin = r.Header.Get("Origin")
		mu.Unlock()
		_, _ = io.WriteString(w, "authenticated DSH")
	}))
	t.Cleanup(upstream.Close)

	authenticatedURL, err := url.Parse(upstream.URL + "/?token=one-time")
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := newEmbeddedProxy(context.Background(), authenticatedURL)
	if err != nil {
		t.Fatalf("newEmbeddedProxy: %v", err)
	}
	t.Cleanup(proxy.Close)

	if strings.Contains(proxy.URL, "one-time") || strings.Contains(proxy.URL, "?") {
		t.Fatalf("public proxy URL leaked upstream credentials: %s", proxy.URL)
	}
	publicURL, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	if publicURL.Hostname() != "127.0.0.1" || publicURL.User == nil {
		t.Fatalf("proxy URL = %q, want credentialed loopback URL", proxy.URL)
	}
	proxyJar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	directClient := &http.Client{Transport: &http.Transport{Proxy: nil}, Jar: proxyJar}
	unauthenticatedURL := *publicURL
	unauthenticatedURL.User = nil
	preClaimResp, err := directClient.Get(unauthenticatedURL.String())
	if err != nil {
		t.Fatal(err)
	}
	_ = preClaimResp.Body.Close()
	if preClaimResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unclaimed proxy status = %d, want 401", preClaimResp.StatusCode)
	}
	directResp, err := directClient.Get(proxy.URL)
	if err != nil {
		t.Fatalf("randomized loopback URL is not directly reachable: %v", err)
	}
	_ = directResp.Body.Close()
	if directResp.StatusCode != http.StatusOK {
		t.Fatalf("direct proxy status = %d, want 200", directResp.StatusCode)
	}
	unauthenticatedResp, err := directClient.Get(unauthenticatedURL.String())
	if err != nil {
		t.Fatal(err)
	}
	_ = unauthenticatedResp.Body.Close()
	if unauthenticatedResp.StatusCode != http.StatusOK {
		t.Fatalf("cookie-authenticated proxy status = %d, want 200", unauthenticatedResp.StatusCode)
	}

	cleanResp, err := (&http.Client{Transport: &http.Transport{Proxy: nil}}).Get(unauthenticatedURL.String())
	if err != nil {
		t.Fatal(err)
	}
	_ = cleanResp.Body.Close()
	if cleanResp.StatusCode != http.StatusOK {
		t.Fatalf("claimed no-referrer proxy status = %d, want 200", cleanResp.StatusCode)
	}

	sameOriginRequest, _ := http.NewRequest(http.MethodGet, unauthenticatedURL.String(), nil)
	sameOriginRequest.Header.Set("Origin", "http://"+publicURL.Host)
	sameOriginResp, err := (&http.Client{Transport: &http.Transport{Proxy: nil}}).Do(sameOriginRequest)
	if err != nil {
		t.Fatal(err)
	}
	_ = sameOriginResp.Body.Close()
	if sameOriginResp.StatusCode != http.StatusOK {
		t.Fatalf("claimed same-origin proxy status = %d, want 200", sameOriginResp.StatusCode)
	}

	crossOriginRequest, _ := http.NewRequest(http.MethodGet, unauthenticatedURL.String(), nil)
	crossOriginRequest.Header.Set("Origin", "https://attacker.invalid")
	crossOriginResp, err := directClient.Do(crossOriginRequest)
	if err != nil {
		t.Fatal(err)
	}
	_ = crossOriginResp.Body.Close()
	if crossOriginResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("claimed cross-origin proxy status = %d, want 401", crossOriginResp.StatusCode)
	}

	client := proxyTestClient(proxy)
	req, _ := http.NewRequest(http.MethodGet, proxy.URL+"api/ping", nil)
	req.Header.Set("Origin", strings.TrimSuffix(proxy.URL, "/"))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("proxy request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "authenticated DSH" {
		t.Fatalf("proxy response = %d %q", resp.StatusCode, body)
	}
	for _, cookie := range resp.Cookies() {
		if cookie.Name == cookieName {
			t.Fatalf("proxy leaked upstream cookie to WebView: %v", resp.Cookies())
		}
	}

	mu.Lock()
	defer mu.Unlock()
	if gotHost != authenticatedURL.Host {
		t.Fatalf("upstream Host = %q, want %q", gotHost, authenticatedURL.Host)
	}
	if gotOrigin != upstream.URL {
		t.Fatalf("upstream Origin = %q, want %q", gotOrigin, upstream.URL)
	}
}

func TestEmbeddedProxyRejectsRequestsWithoutCapabilityHost(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") == "one-time" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		_, _ = io.WriteString(w, "ok")
	}))
	t.Cleanup(upstream.Close)

	authenticatedURL, _ := url.Parse(upstream.URL + "/?token=one-time")
	proxy, err := newEmbeddedProxy(context.Background(), authenticatedURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(proxy.Close)

	badURL := "http://localhost:" + strconv.Itoa(proxy.listener.Addr().(*net.TCPAddr).Port) + "/"
	resp, err := proxyTestClient(proxy).Get(badURL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("wrong-host status = %d, want %d", resp.StatusCode, http.StatusMisdirectedRequest)
	}
}

// A browser never forwards userinfo from a subresource URL (Chromium blocks
// the request outright, WebKit strips the header), so the WebView must be able
// to authenticate with a capability the URL can actually carry: a query
// parameter. This is the regression test for the shipped 0.1.2 adaptation,
// which published a credentialed URL the WebView silently refused.
func TestEmbeddedProxyAcceptsBrowserCapabilityWithoutUserinfo(t *testing.T) {
	const cookieName = "dsh-auth-test"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") == "one-time" {
			http.SetCookie(w, &http.Cookie{
				Name: cookieName, Value: "session", Path: "/",
				HttpOnly: true, SameSite: http.SameSiteStrictMode,
			})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", 403)
			return
		}
		if _, err := r.Cookie(cookieName); err != nil {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, "authenticated DSH")
	}))
	t.Cleanup(upstream.Close)

	authenticatedURL, err := url.Parse(upstream.URL + "/?token=one-time")
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := newEmbeddedProxy(context.Background(), authenticatedURL)
	if err != nil {
		t.Fatalf("newEmbeddedProxy: %v", err)
	}
	t.Cleanup(proxy.Close)

	browserURL, err := url.Parse(proxy.BrowserURL)
	if err != nil {
		t.Fatalf("browser URL %q: %v", proxy.BrowserURL, err)
	}
	if browserURL.User != nil {
		t.Fatalf("browser URL must not carry userinfo: %q", proxy.BrowserURL)
	}
	if got := browserURL.Query().Get(embeddedProxyCapabilityQuery); got == "" {
		t.Fatalf("browser URL must carry the capability query: %q", proxy.BrowserURL)
	}

	plain := &http.Client{Transport: &http.Transport{Proxy: nil}}

	// Pre-claim, a request without the capability is refused.
	uncredentialed := *browserURL
	uncredentialed.RawQuery = ""
	denied, err := plain.Get(uncredentialed.String())
	if err != nil {
		t.Fatal(err)
	}
	_ = denied.Body.Close()
	if denied.StatusCode != http.StatusUnauthorized {
		t.Fatalf("capability-less pre-claim status = %d, want 401", denied.StatusCode)
	}

	// The browser-shaped request carries no Authorization header at all.
	req, err := http.NewRequest(http.MethodGet, proxy.BrowserURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Authorization") != "" {
		t.Fatal("browser-shaped request must not carry Authorization")
	}
	// Headers of the real WKWebView iframe navigation: the Wails origin is a
	// different site from the loopback proxy, so Fetch Metadata marks the
	// request cross-site.
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.Header.Set("Sec-Fetch-Dest", "iframe")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Referer", "wails://wails/")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	resp, err := plain.Do(req)
	if err != nil {
		t.Fatalf("browser-shaped request: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "authenticated DSH" {
		t.Fatalf("browser-shaped response = %d %q", resp.StatusCode, body)
	}
	// Claiming the listener must not exempt subsequent cross-site loads. Drop
	// the Wails referer so the request reaches DSH's own source policy (the
	// proxy would otherwise reject it earlier with 401).
	other, _ := http.NewRequest(http.MethodGet, uncredentialed.String(), nil)
	other.Header = req.Header.Clone()
	other.Header.Del("Referer")
	blocked, err := plain.Do(other)
	if err != nil {
		t.Fatal(err)
	}
	defer blocked.Body.Close()
	if blocked.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site request without capability = %d", blocked.StatusCode)
	}
}

// The cross-site exception is scoped to the capability-bearing iframe entry
// document: only that GET "/" may drop Sec-Fetch-Site. Fetches made after the
// document loads stay same-origin, and every other cross-site request is still
// rejected by DSH's own source policy.
func TestEmbeddedProxyCrossSiteCapabilityExceptionIsScoped(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") == "one-time" {
			http.SetCookie(w, &http.Cookie{Name: "dsh-auth-test", Value: "session", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if _, err := r.Cookie("dsh-auth-test"); err != nil {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><html><body>DSH</body></html>")
	}))
	t.Cleanup(upstream.Close)

	authenticatedURL, _ := url.Parse(upstream.URL + "/?token=one-time")
	proxy, err := newEmbeddedProxy(context.Background(), authenticatedURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(proxy.Close)
	browserURL, err := url.Parse(proxy.BrowserURL)
	if err != nil {
		t.Fatal(err)
	}
	jar, _ := cookiejar.New(nil)
	browser := &http.Client{Transport: &http.Transport{Proxy: nil}, Jar: jar}

	// 1) The capability-bearing iframe entry document is allowed through.
	entry, _ := http.NewRequest(http.MethodGet, browserURL.String(), nil)
	entry.Header.Set("Sec-Fetch-Site", "cross-site")
	entry.Header.Set("Sec-Fetch-Dest", "iframe")
	entry.Header.Set("Sec-Fetch-Mode", "navigate")
	entry.Header.Set("Sec-Fetch-User", "?1")
	entry.Header.Set("Referer", "wails://wails/")
	resp, err := browser.Do(entry)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("capability iframe entry status = %d, want 200", resp.StatusCode)
	}

	// 2) Once the document is loaded, an ordinary same-origin fetch (local
	// cookie, no capability) still reaches the app.
	sameOrigin, _ := http.NewRequest(http.MethodGet, "http://"+browserURL.Host+"/api/session/list", nil)
	sameOrigin.Header.Set("Sec-Fetch-Site", "same-origin")
	sameOriginResp, err := browser.Do(sameOrigin)
	if err != nil {
		t.Fatal(err)
	}
	_ = sameOriginResp.Body.Close()
	if sameOriginResp.StatusCode != http.StatusOK {
		t.Fatalf("same-origin fetch after entry = %d, want 200", sameOriginResp.StatusCode)
	}

	// 3) The same capability on another path is not an entry document: the
	// cross-site marker stays and DSH rejects it.
	otherPath := *browserURL
	otherPath.Path = "/api/session/list"
	otherReq, _ := http.NewRequest(http.MethodGet, otherPath.String(), nil)
	otherReq.Header.Set("Sec-Fetch-Site", "cross-site")
	otherReq.Header.Set("Sec-Fetch-Dest", "empty")
	otherReq.Header.Set("Sec-Fetch-Mode", "cors")
	otherResp, err := browser.Do(otherReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = otherResp.Body.Close()
	if otherResp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site capability request to another path = %d, want 403", otherResp.StatusCode)
	}

	// 4) The exception is GET-only: a cross-site POST to the root stays blocked.
	postReq, _ := http.NewRequest(http.MethodPost, browserURL.String(), nil)
	postReq.Header.Set("Sec-Fetch-Site", "cross-site")
	postReq.Header.Set("Sec-Fetch-Dest", "iframe")
	postResp, err := browser.Do(postReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = postResp.Body.Close()
	if postResp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site POST to root = %d, want 403", postResp.StatusCode)
	}

	// 5) WebKit builds that omit Sec-Fetch-Dest still get the entry exception.
	noDest, _ := http.NewRequest(http.MethodGet, browserURL.String(), nil)
	noDest.Header.Set("Sec-Fetch-Site", "cross-site")
	noDestResp, err := browser.Do(noDest)
	if err != nil {
		t.Fatal(err)
	}
	_ = noDestResp.Body.Close()
	if noDestResp.StatusCode != http.StatusOK {
		t.Fatalf("capability entry without Sec-Fetch-Dest = %d, want 200", noDestResp.StatusCode)
	}
}

func TestDSHManagerPublishesEmbeddedProxyURL(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") == "one-time" {
			http.SetCookie(w, &http.Cookie{Name: "dsh-auth-test", Value: "session", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if _, err := r.Cookie("dsh-auth-test"); err != nil {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		_, _ = io.WriteString(w, "authenticated DSH")
	}))
	t.Cleanup(upstream.Close)
	upstreamURL, _ := url.Parse(upstream.URL)
	port, _ := strconv.Atoi(upstreamURL.Port())

	m := newDSHManager(&App{})
	m.port = port
	line := "dsh web: " + upstream.URL + "/?token=one-time"
	if !m.captureAdvertisedURL(context.Background(), line) {
		t.Fatal("captureAdvertisedURL failed")
	}
	t.Cleanup(m.stopEmbeddedProxy)

	status := m.current()
	if status.URL == "" || strings.Contains(status.URL, "one-time") || status.URL == upstream.URL+"/?token=one-time" {
		t.Fatalf("published unsafe embedded URL: %q", status.URL)
	}
	m.mu.Lock()
	proxy := m.embedProxy
	m.mu.Unlock()
	resp, err := proxyTestClient(proxy).Get(status.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || string(body) != "authenticated DSH" {
		t.Fatalf("embedded response = %d %q", resp.StatusCode, body)
	}
}

func TestRemoteProxyChainsThroughAuthenticatedEmbeddedProxy(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") == "one-time" {
			http.SetCookie(w, &http.Cookie{Name: "dsh-auth-test", Value: "session", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if _, err := r.Cookie("dsh-auth-test"); err != nil {
			http.Error(w, "authentication required", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<html><head></head><body>authenticated DSH</body></html>")
	}))
	t.Cleanup(upstream.Close)
	authenticatedURL, _ := url.Parse(upstream.URL + "/?token=one-time")
	embedded, err := newEmbeddedProxy(context.Background(), authenticatedURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(embedded.Close)

	t.Setenv(stateDirEnv, t.TempDir())
	remote := newRemoteManager(nil)
	if _, err := remote.enable(embedded.URL); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(remote.disable)
	addr := fmt.Sprintf("127.0.0.1:%d", remote.status().Port)
	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, dialErr := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if dialErr == nil {
			_ = conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("remote server did not start: %v", dialErr)
		}
	}
	base := "https://" + addr
	jwt := pairJWT(t, remote, base)
	resp, body := authedGet(t, base, jwt)
	if resp.StatusCode != http.StatusOK || !bytes.Contains(body, []byte("authenticated DSH")) {
		t.Fatalf("remote chained response = %d %q", resp.StatusCode, body)
	}
}

func proxyTestClient(proxy *embeddedProxy) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, proxy.listener.Addr().String())
		},
	}}
}
