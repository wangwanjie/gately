package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// API 限额用完返回 403 时，应改读发布页得到最新标签与附件列表。
func TestFetchLatestReleaseFallsBackToWebOn403(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/latest":
			http.Error(w, "rate limit exceeded", http.StatusForbidden)
		case "/web/releases/latest":
			http.Redirect(w, r, srv.URL+"/web/releases/tag/v1.2.3", http.StatusFound)
		case "/web/releases/expanded_assets/v1.2.3":
			_, _ = w.Write([]byte(`<a href="/o/r/releases/download/v1.2.3/checksums.txt">x</a>
<a href="/o/r/releases/download/v1.2.3/gately_v1.2.3_linux_amd64.tar.gz">y</a>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	oldAPI, oldWeb := releaseAPI, releaseWebBase
	defer func() { releaseAPI, releaseWebBase = oldAPI, oldWeb }()
	releaseAPI, releaseWebBase = srv.URL+"/api/latest", srv.URL+"/web"

	rel, err := fetchLatestRelease(context.Background(), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if rel.TagName != "v1.2.3" {
		t.Fatalf("标签 = %q", rel.TagName)
	}
	a := rel.asset("gately_v1.2.3_linux_amd64.tar.gz")
	if a == nil || a.URL != srv.URL+"/web/releases/download/v1.2.3/gately_v1.2.3_linux_amd64.tar.gz" {
		t.Fatalf("附件 = %+v", a)
	}
	if rel.asset("checksums.txt") == nil {
		t.Fatal("缺少 checksums.txt")
	}
}

// 检查更新遇到 403 时，用发布页得到最新版本号，并把限额原因作为安全公告的读取错误返回。
func TestFetchUpdateInfoFallsBackToWebOn403(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases":
			http.Error(w, "rate limit exceeded", http.StatusForbidden)
		case "/web/releases/latest":
			http.Redirect(w, r, srv.URL+"/web/releases/tag/v1.2.3", http.StatusFound)
		case "/web/releases/expanded_assets/v1.2.3":
			_, _ = w.Write([]byte(`<a href="/o/r/releases/download/v1.2.3/checksums.txt">x</a>`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	oldRel, oldWeb := releasesAPI, releaseWebBase
	defer func() { releasesAPI, releaseWebBase = oldRel, oldWeb }()
	releasesAPI, releaseWebBase = srv.URL+"/releases", srv.URL+"/web"

	c, advErr, err := fetchUpdateInfo(context.Background(), srv.Client())
	if err != nil {
		t.Fatal(err)
	}
	if c.Latest == nil || c.Latest.Version != "v1.2.3" {
		t.Fatalf("最新版本 = %+v", c.Latest)
	}
	if advErr == nil {
		t.Fatal("应带回限额原因")
	}
}
