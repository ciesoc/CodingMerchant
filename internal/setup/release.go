package setup

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"CodingMerchant/internal/config"
)

const (
	GitHubRepoOwner  = "ciesoc"
	GitHubRepoName   = "coding-merchant"
	DefaultAPIURL    = "https://api.github.com/repos/ciesoc/coding-merchant/releases/latest"
	DefaultWebRelURL = "https://github.com/ciesoc/coding-merchant/releases"
)

type ReleaseCheckResult struct {
	CurrentTag   string `json:"current_tag"`
	CurrentBuild string `json:"current_build"`
	LatestTag    string `json:"latest_tag"`
	ReleaseName  string `json:"release_name,omitempty"`
	HasUpdate    bool   `json:"has_update"`
	NoReleases   bool   `json:"no_releases,omitempty"`
	ReleaseURL   string `json:"release_url"`
	ProxiedURL   string `json:"proxied_url,omitempty"`
	PublishedAt  string `json:"published_at,omitempty"`
	Source       string `json:"source"`
	Error        string `json:"error,omitempty"`
}

// CheckLatestRelease checks GitHub releases for ciesoc/coding-merchant using configured proxy / reverse proxy.
func CheckLatestRelease(ctx context.Context, currentTag, currentBuild string, netCfg config.NetworkConfig) ReleaseCheckResult {
	return CheckReleaseWithBase(ctx, currentTag, currentBuild, netCfg, DefaultAPIURL, DefaultWebRelURL)
}

// CheckReleaseWithBase allows overriding GitHub endpoints (used in unit tests).
func CheckReleaseWithBase(ctx context.Context, currentTag, currentBuild string, netCfg config.NetworkConfig, apiURL, webReleasesURL string) ReleaseCheckResult {
	res := ReleaseCheckResult{
		CurrentTag:   currentTag,
		CurrentBuild: currentBuild,
		LatestTag:    "",
		ReleaseURL:   webReleasesURL,
		Source:       "github-api",
	}
	if strings.EqualFold(strings.TrimSpace(netCfg.Mode), "offline") {
		res.Source = "offline"
		res.Error = "offline mode active"
		return res
	}

	client, err := buildHTTPClient(netCfg, 10*time.Second)
	if err != nil {
		res.Source = "error"
		res.Error = err.Error()
		return res
	}

	revProxy := normalizeReverseProxy(netCfg.GitHubReverseProxy)
	if revProxy != "" {
		res.ProxiedURL = revProxy + "/" + webReleasesURL
	}

	tag, name, htmlURL, pubAt, noRel, apiErr := fetchGitHubLatestAPI(ctx, client, apiURL)
	if noRel && strings.HasSuffix(apiURL, "/releases/latest") {
		repoAPIBase := strings.TrimSuffix(apiURL, "/releases/latest")
		if pTag, pName, pHTML, pPub, ok := fetchGitHubFirstRelease(ctx, client, repoAPIBase+"/releases?per_page=1"); ok {
			tag, name, htmlURL, pubAt, noRel, apiErr = pTag, pName, pHTML, pPub, false, nil
			res.Source = "github-releases"
		} else if tTag, ok := fetchGitHubFirstTag(ctx, client, repoAPIBase+"/tags?per_page=1"); ok {
			tag, htmlURL, noRel, apiErr = tTag, strings.TrimRight(webReleasesURL, "/")+"/tag/"+tTag, false, nil
			res.Source = "github-tags"
		}
	}
	if apiErr != nil && revProxy != "" {
		// Fallback through GitHub reverse proxy
		if pTag, pName, pHTML, pPub, pNoRel, pErr := fetchGitHubLatestAPI(ctx, client, revProxy+"/"+apiURL); pErr == nil {
			tag, name, htmlURL, pubAt, noRel, apiErr = pTag, pName, pHTML, pPub, pNoRel, nil
			res.Source = "reverse-proxy-api"
		} else if rTag, rURL, rErr := probeLatestRedirect(ctx, client, revProxy+"/"+strings.TrimRight(webReleasesURL, "/")+"/latest"); rErr == nil && rTag != "" {
			tag = rTag
			htmlURL = rURL
			noRel = false
			apiErr = nil
			res.Source = "reverse-proxy-redirect"
		}
	}

	if noRel {
		res.NoReleases = true
		res.HasUpdate = false
		res.LatestTag = ""
		return res
	}
	if apiErr != nil {
		res.Source = "error"
		res.Error = apiErr.Error()
		return res
	}

	if tag != "" {
		res.LatestTag = tag
	}
	res.ReleaseName = name
	res.PublishedAt = pubAt
	if htmlURL != "" {
		res.ReleaseURL = htmlURL
	}
	if revProxy != "" && res.ReleaseURL != "" {
		res.ProxiedURL = revProxy + "/" + res.ReleaseURL
	}
	res.HasUpdate = IsNewerTag(currentTag, currentBuild, res.LatestTag)
	return res
}

func fetchGitHubLatestAPI(ctx context.Context, client *http.Client, targetURL string) (tag, name, htmlURL, pubAt string, noReleases bool, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", "", "", "", false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "CodingMerchant-Setup/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", "", false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return "", "", "", "", true, nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", "", "", "", false, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var payload struct {
		TagName     string `json:"tag_name"`
		Name        string `json:"name"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return "", "", "", "", false, err
	}
	if strings.TrimSpace(payload.TagName) == "" {
		return "", "", "", "", true, nil
	}
	return strings.TrimSpace(payload.TagName), strings.TrimSpace(payload.Name), strings.TrimSpace(payload.HTMLURL), strings.TrimSpace(payload.PublishedAt), false, nil
}

func fetchGitHubFirstRelease(ctx context.Context, client *http.Client, targetURL string) (tag, name, htmlURL, pubAt string, ok bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", "", "", "", false
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "CodingMerchant-Setup/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", "", "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", "", "", false
	}
	var items []struct {
		TagName     string `json:"tag_name"`
		Name        string `json:"name"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
		Draft       bool   `json:"draft"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&items); err != nil {
		return "", "", "", "", false
	}
	for _, it := range items {
		if !it.Draft && strings.TrimSpace(it.TagName) != "" {
			return strings.TrimSpace(it.TagName), strings.TrimSpace(it.Name), strings.TrimSpace(it.HTMLURL), strings.TrimSpace(it.PublishedAt), true
		}
	}
	return "", "", "", "", false
}

func fetchGitHubFirstTag(ctx context.Context, client *http.Client, targetURL string) (tag string, ok bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "CodingMerchant-Setup/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", false
	}
	var items []struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&items); err != nil {
		return "", false
	}
	for _, it := range items {
		if strings.TrimSpace(it.Name) != "" {
			return strings.TrimSpace(it.Name), true
		}
	}
	return "", false
}

func probeLatestRedirect(ctx context.Context, baseClient *http.Client, targetURL string) (string, string, error) {
	noRedirectClient := *baseClient
	noRedirectClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", "CodingMerchant-Setup/1.0")

	resp, err := noRedirectClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	loc := resp.Header.Get("Location")
	if idx := strings.LastIndex(loc, "/releases/tag/"); idx != -1 {
		tag := strings.Trim(loc[idx+len("/releases/tag/"):], "/ ")
		if tag != "" {
			return tag, fmt.Sprintf("%s/tag/%s", strings.TrimRight(DefaultWebRelURL, "/"), tag), nil
		}
	}
	return "", "", errors.New("no release tag redirect found")
}

// IsNewerTag compares release tags cleanly across date-based tags (v20261204) and semver tags.
func IsNewerTag(currentTag, currentBuild, latestTag string) bool {
	cur := strings.TrimSpace(currentTag)
	lat := strings.TrimSpace(latestTag)
	if lat == "" || strings.EqualFold(cur, lat) {
		return false
	}

	curBase, curPre := splitTag(cur)
	latBase, latPre := splitTag(lat)
	if curBase == "" && currentBuild != "" {
		curBase = currentBuild
	}
	curNums := parseIntParts(curBase)
	latNums := parseIntParts(latBase)
	if len(curNums) > 0 && len(latNums) > 0 {
		// Detect date-based major (e.g. 20261203) vs semver major (e.g. 1.0.0)
		curDateLike := curNums[0] >= 20000000
		latDateLike := latNums[0] >= 20000000
		if curDateLike == latDateLike {
			maxLen := len(curNums)
			if len(latNums) > maxLen {
				maxLen = len(latNums)
			}
			for i := 0; i < maxLen; i++ {
				var c, l int
				if i < len(curNums) {
					c = curNums[i]
				}
				if i < len(latNums) {
					l = latNums[i]
				}
				if l > c {
					return true
				}
				if l < c {
					return false
				}
			}
			// Same numeric version: identical suffix (ignoring spaces/case) is same version; stable release > prerelease
			if strings.EqualFold(curPre, latPre) {
				return false
			}
			if curPre != "" && latPre == "" {
				return true
			}
			return false
		}
	}
	return !strings.EqualFold(curBase, latBase)
}

func splitTag(tag string) (base string, pre string) {
	t := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(tag), "v"), "V")
	if idx := strings.IndexByte(t, '-'); idx != -1 {
		return strings.TrimSpace(t[:idx]), strings.TrimSpace(t[idx+1:])
	}
	return strings.TrimSpace(t), ""
}

func parseIntParts(s string) []int {
	if s == "" {
		return nil
	}
	raw := strings.Split(s, ".")
	out := make([]int, 0, len(raw))
	for _, p := range raw {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return nil
		}
		out = append(out, n)
	}
	return out
}

func normalizeReverseProxy(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		s = "https://" + s
	}
	return strings.TrimRight(s, "/")
}

func buildHTTPClient(netCfg config.NetworkConfig, timeout time.Duration) (*http.Client, error) {
	transport := &http.Transport{
		DialContext: (&net.Dialer{Timeout: timeout}).DialContext,
	}

	pType := strings.ToLower(strings.TrimSpace(netCfg.ProxyType))
	pRaw := strings.TrimSpace(netCfg.ProxyURL)

	switch pType {
	case "", "none":
		// Direct or system default disabled cleanly
	case "http", "https":
		if pRaw == "" {
			return nil, errors.New("HTTP proxy address is required")
		}
		if !strings.Contains(pRaw, "://") {
			pRaw = "http://" + pRaw
		}
		u, err := url.Parse(pRaw)
		if err != nil || u.Host == "" {
			return nil, fmt.Errorf("invalid HTTP proxy URL: %q", netCfg.ProxyURL)
		}
		transport.Proxy = http.ProxyURL(u)
	case "socks5":
		if pRaw == "" {
			return nil, errors.New("SOCKS5 proxy address is required")
		}
		if !strings.Contains(pRaw, "://") {
			pRaw = "socks5://" + pRaw
		}
		u, err := url.Parse(pRaw)
		if err != nil || u.Host == "" {
			return nil, fmt.Errorf("invalid SOCKS5 proxy URL: %q", netCfg.ProxyURL)
		}
		transport.Proxy = nil
		transport.DialContext = socks5Dialer(u, timeout)
	default:
		return nil, fmt.Errorf("unsupported proxy_type: %q", netCfg.ProxyType)
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}, nil
}

// socks5Dialer implements zero-dependency pure-Go RFC 1928 (+ RFC 1929 auth) TCP dialer.
func socks5Dialer(proxyURL *url.URL, timeout time.Duration) func(ctx context.Context, network, addr string) (net.Conn, error) {
	proxyAddr := proxyURL.Host
	if _, _, err := net.SplitHostPort(proxyAddr); err != nil {
		proxyAddr = net.JoinHostPort(proxyAddr, "1080")
	}
	var user, pass string
	hasAuth := false
	if proxyURL.User != nil {
		user = proxyURL.User.Username()
		pass, _ = proxyURL.User.Password()
		hasAuth = user != "" || pass != ""
	}

	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network != "tcp" && network != "tcp4" && network != "tcp6" {
			return nil, fmt.Errorf("socks5 supports tcp only, got %s", network)
		}
		dialer := &net.Dialer{Timeout: timeout}
		conn, err := dialer.DialContext(ctx, "tcp", proxyAddr)
		if err != nil {
			return nil, fmt.Errorf("connect socks5 proxy %s: %w", proxyAddr, err)
		}
		_ = conn.SetDeadline(time.Now().Add(timeout))
		defer func() { _ = conn.SetDeadline(time.Time{}) }()

		// Greeting
		var greet []byte
		if hasAuth {
			greet = []byte{0x05, 0x02, 0x00, 0x02}
		} else {
			greet = []byte{0x05, 0x01, 0x00}
		}
		if _, err := conn.Write(greet); err != nil {
			_ = conn.Close()
			return nil, err
		}
		choice := make([]byte, 2)
		if _, err := io.ReadFull(conn, choice); err != nil {
			_ = conn.Close()
			return nil, err
		}
		if choice[0] != 0x05 || choice[1] == 0xFF {
			_ = conn.Close()
			return nil, errors.New("socks5: no acceptable authentication method")
		}
		if choice[1] == 0x02 {
			if len(user) > 255 || len(pass) > 255 {
				_ = conn.Close()
				return nil, errors.New("socks5: username/password too long")
			}
			authReq := make([]byte, 0, 3+len(user)+len(pass))
			authReq = append(authReq, 0x01, byte(len(user)))
			authReq = append(authReq, []byte(user)...)
			authReq = append(authReq, byte(len(pass)))
			authReq = append(authReq, []byte(pass)...)
			if _, err := conn.Write(authReq); err != nil {
				_ = conn.Close()
				return nil, err
			}
			authResp := make([]byte, 2)
			if _, err := io.ReadFull(conn, authResp); err != nil {
				_ = conn.Close()
				return nil, err
			}
			if authResp[1] != 0x00 {
				_ = conn.Close()
				return nil, errors.New("socks5: authentication failed")
			}
		}

		// Connect request
		host, portStr, err := net.SplitHostPort(addr)
		if err != nil {
			_ = conn.Close()
			return nil, err
		}
		portNum, err := strconv.Atoi(portStr)
		if err != nil || portNum < 1 || portNum > 65535 {
			_ = conn.Close()
			return nil, fmt.Errorf("socks5: invalid target port %q", portStr)
		}

		req := make([]byte, 0, 7+len(host))
		req = append(req, 0x05, 0x01, 0x00)
		if ip := net.ParseIP(host); ip != nil {
			if v4 := ip.To4(); v4 != nil {
				req = append(req, 0x01)
				req = append(req, v4...)
			} else {
				req = append(req, 0x04)
				req = append(req, ip.To16()...)
			}
		} else {
			if len(host) > 255 {
				_ = conn.Close()
				return nil, errors.New("socks5: target domain too long")
			}
			req = append(req, 0x03, byte(len(host)))
			req = append(req, []byte(host)...)
		}
		var portBuf [2]byte
		binary.BigEndian.PutUint16(portBuf[:], uint16(portNum))
		req = append(req, portBuf[:]...)

		if _, err := conn.Write(req); err != nil {
			_ = conn.Close()
			return nil, err
		}

		hdr := make([]byte, 4)
		if _, err := io.ReadFull(conn, hdr); err != nil {
			_ = conn.Close()
			return nil, err
		}
		if hdr[0] != 0x05 || hdr[1] != 0x00 {
			_ = conn.Close()
			return nil, fmt.Errorf("socks5: connect failed with reply code 0x%02x", hdr[1])
		}
		switch hdr[3] {
		case 0x01:
			if _, err := io.ReadFull(conn, make([]byte, 4+2)); err != nil {
				_ = conn.Close()
				return nil, err
			}
		case 0x03:
			lenBuf := make([]byte, 1)
			if _, err := io.ReadFull(conn, lenBuf); err != nil {
				_ = conn.Close()
				return nil, err
			}
			if _, err := io.ReadFull(conn, make([]byte, int(lenBuf[0])+2)); err != nil {
				_ = conn.Close()
				return nil, err
			}
		case 0x04:
			if _, err := io.ReadFull(conn, make([]byte, 16+2)); err != nil {
				_ = conn.Close()
				return nil, err
			}
		default:
			_ = conn.Close()
			return nil, errors.New("socks5: unknown address type in reply")
		}
		return conn, nil
	}
}
