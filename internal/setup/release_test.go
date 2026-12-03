package setup

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"CodingMerchant/internal/config"
)

func TestIsNewerTag(t *testing.T) {
	if !IsNewerTag("v20261203-canary", "20261203", "v20261204") {
		t.Fatalf("expected v20261204 > v20261203-canary")
	}
	if IsNewerTag("v20261203-canary", "20261203", "v20261203-canary") {
		t.Fatalf("expected identical tag not newer")
	}
	if IsNewerTag("v20261203-canary", "20261203", "v20261202") {
		t.Fatalf("expected older date tag not newer")
	}
	if !IsNewerTag("v20261203-canary", "20261203", "v20261203") {
		t.Fatalf("expected stable release on same build newer than canary")
	}
	if IsNewerTag("v20261203 - Alpha", "20261203", "v20261203-alpha") {
		t.Fatalf("expected v20261203-alpha not newer than v20261203 - Alpha")
	}
	if !IsNewerTag("v20261203 - Alpha", "20261203", "v20261204-alpha") {
		t.Fatalf("expected v20261204-alpha newer than v20261203 - Alpha")
	}
}

func TestCheckReleaseWithBaseAndProxy(t *testing.T) {
	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/notfound" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"tag_name": "v20261205",
			"name": "Canary 20261205",
			"html_url": "https://github.com/ciesoc/coding-merchant/releases/tag/v20261205",
			"published_at": "2026-12-05T00:00:00Z"
		}`))
	}))
	defer apiSrv.Close()

	netCfg := config.NetworkConfig{
		Mode:               "online",
		ProxyType:          "none",
		GitHubReverseProxy: "https://ghfast.top/",
	}

	res := CheckReleaseWithBase(context.Background(), "v20261203-canary", "20261203", netCfg, apiSrv.URL+"/latest", "https://github.com/ciesoc/coding-merchant/releases")
	if !res.HasUpdate || res.LatestTag != "v20261205" {
		t.Fatalf("unexpected release result: %+v", res)
	}
	if !strings.HasPrefix(res.ProxiedURL, "https://ghfast.top/") {
		t.Fatalf("expected proxied URL with ghfast.top, got %q", res.ProxiedURL)
	}

	resNoRel := CheckReleaseWithBase(context.Background(), "v20261203-canary", "20261203", netCfg, apiSrv.URL+"/notfound", "https://github.com/ciesoc/coding-merchant/releases")
	if !resNoRel.NoReleases || resNoRel.HasUpdate {
		t.Fatalf("expected no_releases=true and has_update=false, got %+v", resNoRel)
	}

	// Test HTTP Proxy routing
	proxyHit := false
	proxySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHit = true
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tag_name":"v20261203-canary","html_url":"https://github.com/ciesoc/coding-merchant/releases/tag/v20261203-canary"}`))
	}))
	defer proxySrv.Close()

	proxyCfg := config.NetworkConfig{
		Mode:      "online",
		ProxyType: "http",
		ProxyURL:  proxySrv.URL,
	}
	resProxy := CheckReleaseWithBase(context.Background(), "v20261203-canary", "20261203", proxyCfg, "http://example.invalid/latest", "https://github.com/ciesoc/coding-merchant/releases")
	if !proxyHit || resProxy.HasUpdate || resProxy.Error != "" {
		t.Fatalf("expected HTTP proxy hit with no update/error, got hit=%v res=%+v", proxyHit, resProxy)
	}
}
