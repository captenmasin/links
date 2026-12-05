package linkmeta

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (r roundTrip) RoundTrip(request *http.Request) (*http.Response, error) { return r(request) }

func TestMetadataPriorityAndRelativeImages(t *testing.T) {
	page, _ := url.Parse("https://example.com/posts/story")
	result, image, err := parse(strings.NewReader(`<head><base href="/media/"><title>Fallback title</title><meta property="og:title" content="A &amp; B"><meta name="description" content="Fallback"><meta property="og:description" content=" Page   description "><meta property="og:site_name" content="Example"><meta property="og:image" content="cover.jpg"></head>`), page)
	if err != nil || result.Title != "A & B" || result.Description != "Page description" || result.SiteName != "Example" || image != "https://example.com/media/cover.jpg" {
		t.Fatalf("unexpected metadata: %+v %s %v", result, image, err)
	}
	result, image, err = parse(strings.NewReader(`<title>A regular &amp; useful title</title><meta name="twitter:image" content="//images.example.com/photo.png"><body>`), page)
	if err != nil || result.Title != "A regular & useful title" || image != "https://images.example.com/photo.png" {
		t.Fatalf("fallback metadata: %+v %s %v", result, image, err)
	}
}

func TestFetchExtractsArticleWithoutNavigationAndRejectsUnsafeImages(t *testing.T) {
	requests := 0
	fetcher := &Fetcher{Client: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		requests++
		body := `<html><head><title>Article</title><meta property="og:image" content="http://127.0.0.1/secret"></head><body><nav>Secret navigation phrase</nav><article><h1>Article</h1><p>` + strings.Repeat("Cobalt otters explore the river. This paragraph belongs to the article, with enough text to be read. ", 12) + `</p></article><script>dangerous script phrase</script></body></html>`
		return &http.Response{StatusCode: 200, Request: r, Header: http.Header{"Content-Type": {"text/html; charset=utf-8"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}}
	result, err := fetcher.Fetch(context.Background(), "https://example.com/article")
	if err != nil || !strings.Contains(result.ArticleText, "Cobalt otters") || strings.Contains(result.ArticleText, "Secret navigation") || strings.Contains(result.ArticleText, "dangerous script") || requests != 1 {
		t.Fatalf("unexpected article: %+v requests=%d err=%v", result, requests, err)
	}
	if _, err := fetcher.Fetch(context.Background(), "http://127.0.0.1"); err == nil || requests != 1 {
		t.Fatal("private request was not blocked")
	}
}

func TestPublicAddressesAndRedirects(t *testing.T) {
	for _, value := range []string{"127.0.0.1", "10.1.2.3", "192.168.1.2", "169.254.169.254", "100.64.0.1", "::1", "::ffff:127.0.0.1", "fc00::1", "2001:db8::1", "64:ff9b::7f00:1"} {
		if publicIP(netip.MustParseAddr(value)) {
			t.Errorf("allowed %s", value)
		}
	}
	for _, value := range []string{"1.1.1.1", "8.8.8.8", "2606:4700:4700::1111"} {
		if !publicIP(netip.MustParseAddr(value)) {
			t.Errorf("blocked %s", value)
		}
	}
	for _, value := range []string{"http://localhost:8020/", "file:///etc/passwd", "http://user:pass@example.com", "http://[::1]/"} {
		u, _ := url.Parse(value)
		if err := checkRedirect(&http.Request{URL: u}, []*http.Request{{}}); err == nil {
			t.Errorf("allowed redirect to %s", value)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := publicDial(ctx, "tcp", "127.0.0.1:80"); err == nil {
		t.Fatal("dial should reject private host")
	}
}

func TestURLAndFileDuplicates(t *testing.T) {
	if URLKey("https://Example.com:443?b=2&a=1&utm_source=mail#top") != URLKey("https://example.com/?a=1&b=2") {
		t.Fatal("equivalent URLs differ")
	}
	if URLKey("https://example.com/?a=2") == URLKey("https://example.com/?a=1") {
		t.Fatal("different pages match")
	}
	a, _ := FileHash(strings.NewReader("same bytes"))
	b, _ := FileHash(bytes.NewReader([]byte("same bytes")))
	c, _ := FileHash(strings.NewReader("other bytes"))
	if a != b || a == c {
		t.Fatal("content hashes do not distinguish files")
	}
}
