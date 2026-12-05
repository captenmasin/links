package linkmeta

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	readability "codeberg.org/readeck/go-readability/v2"
	"github.com/andybalholm/cascadia"
	"github.com/gabriel-vasile/mimetype"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const maxHTML = 8 << 20
const maxImage = 5 << 20

var articleWidgets = cascadia.MustCompile(`nav, aside, footer, form, [role="navigation"], [role="complementary"], #utility-bar, [data-jwp-carousel], .ecom-root, .ad-unit, [class*="newsletter" i], [class*="authorbio" i], [class*="author-bio" i]`)

type Result struct {
	Title       string
	Description string
	SiteName    string
	ArticleText string
	Image       []byte
	ImageType   string
}

type Fetcher struct{ Client *http.Client }

func New() *Fetcher {
	transport := &http.Transport{
		DialContext:           publicDial,
		TLSHandshakeTimeout:   3 * time.Second,
		ResponseHeaderTimeout: 4 * time.Second,
		IdleConnTimeout:       30 * time.Second,
		MaxIdleConns:          8,
	}
	return &Fetcher{Client: &http.Client{Transport: transport, Timeout: 6 * time.Second, CheckRedirect: checkRedirect}}
}

func (f *Fetcher) Fetch(ctx context.Context, link string) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	response, err := f.get(ctx, link, "text/html,application/xhtml+xml")
	if err != nil {
		return Result{}, err
	}
	defer response.Body.Close()
	contentType := strings.ToLower(response.Header.Get("Content-Type"))
	if !strings.Contains(contentType, "text/html") && !strings.Contains(contentType, "application/xhtml+xml") {
		return Result{}, errors.New("not an HTML page")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxHTML+1))
	if err != nil {
		return Result{}, err
	}
	if len(data) > maxHTML {
		return Result{}, errors.New("HTML page exceeds 8 MiB")
	}
	reader, err := charset.NewReader(bytes.NewReader(data), contentType)
	if err != nil {
		return Result{}, err
	}
	data, err = io.ReadAll(reader)
	if err != nil {
		return Result{}, err
	}
	result, imageURL, err := parse(bytes.NewReader(data), response.Request.URL)
	if err != nil {
		return Result{}, err
	}
	if doc, err := html.Parse(bytes.NewReader(data)); err == nil {
		for _, widget := range cascadia.QueryAll(doc, articleWidgets) {
			if widget.Parent != nil {
				widget.Parent.RemoveChild(widget)
			}
		}
		parser := readability.NewParser()
		parser.MaxElemsToParse = 15000
		if article, err := parser.ParseDocument(doc, response.Request.URL); err == nil {
			var text bytes.Buffer
			if article.RenderText(&text) == nil {
				result.ArticleText = strings.TrimSpace(text.String())
				if len(result.ArticleText) > 250000 {
					result.ArticleText = clean(result.ArticleText, 100000)
				}
			}
			if result.SiteName == "" {
				result.SiteName = clean(article.SiteName(), 255)
			}
		}
	}
	if imageURL != "" {
		imageResponse, err := f.get(ctx, imageURL, "image/avif,image/webp,image/png,image/jpeg,image/gif")
		if err == nil {
			defer imageResponse.Body.Close()
			data, err := io.ReadAll(io.LimitReader(imageResponse.Body, maxImage+1))
			if err == nil && len(data) > 0 && len(data) <= maxImage {
				detected := mimetype.Detect(data).String()
				switch detected {
				case "image/jpeg", "image/png", "image/gif", "image/webp", "image/avif":
					result.Image = data
					result.ImageType = detected
				}
			}
		}
	}
	return result, nil
}

func (f *Fetcher) get(ctx context.Context, link, accept string) (*http.Response, error) {
	parsed, err := url.Parse(link)
	if err != nil {
		return nil, err
	}
	if err := validateURL(parsed); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Stash/1.0 (link preview)")
	request.Header.Set("Accept", accept)
	response, err := f.Client.Do(request)
	if err != nil {
		var failure *url.Error
		if errors.As(err, &failure) {
			return nil, fmt.Errorf("page fetch failed: %w", failure.Err)
		}
		return nil, err
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		response.Body.Close()
		return nil, fmt.Errorf("page returned HTTP %d", response.StatusCode)
	}
	return response, nil
}

func parse(reader io.Reader, page *url.URL) (Result, string, error) {
	tokens := html.NewTokenizer(reader)
	tags := map[string]string{}
	title := ""
	inTitle := false
	base := page
	for {
		kind := tokens.Next()
		switch kind {
		case html.ErrorToken:
			if err := tokens.Err(); err != io.EOF {
				return Result{}, "", err
			}
			return parsed(tags, title, base)
		case html.StartTagToken, html.SelfClosingTagToken:
			tag := tokens.Token()
			if tag.Data == "body" {
				return parsed(tags, title, base)
			}
			if tag.Data == "title" {
				inTitle = true
			}
			attrs := map[string]string{}
			for _, attr := range tag.Attr {
				attrs[strings.ToLower(attr.Key)] = attr.Val
			}
			if tag.Data == "base" && base == page {
				if value, err := page.Parse(attrs["href"]); err == nil && validateURL(value) == nil {
					base = value
				}
			}
			if tag.Data == "meta" {
				key := strings.ToLower(attrs["property"])
				if key == "" {
					key = strings.ToLower(attrs["name"])
				}
				if tags[key] == "" {
					tags[key] = attrs["content"]
				}
			}
		case html.TextToken:
			if inTitle {
				title += string(tokens.Text())
			}
		case html.EndTagToken:
			name, _ := tokens.TagName()
			if string(name) == "title" {
				inTitle = false
			}
			if string(name) == "head" {
				return parsed(tags, title, base)
			}
		}
	}
}

func parsed(tags map[string]string, title string, base *url.URL) (Result, string, error) {
	first := func(values ...string) string {
		for _, value := range values {
			if strings.TrimSpace(value) != "" {
				return value
			}
		}
		return ""
	}
	result := Result{SiteName: clean(tags["og:site_name"], 255), Title: clean(first(tags["og:title"], tags["twitter:title"], title), 255), Description: clean(first(tags["og:description"], tags["twitter:description"], tags["description"]), 2000)}
	image := first(tags["og:image:secure_url"], tags["og:image"], tags["twitter:image"], tags["twitter:image:src"])
	if image != "" {
		if resolved, err := base.Parse(strings.TrimSpace(image)); err == nil && validateURL(resolved) == nil {
			return result, resolved.String(), nil
		}
	}
	return result, "", nil
}

func clean(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	runes := []rune(value)
	if len(runes) > limit {
		value = string(runes[:limit])
	}
	return value
}

func checkRedirect(request *http.Request, previous []*http.Request) error {
	if len(previous) >= 5 {
		return errors.New("too many redirects")
	}
	request.Header.Del("Referer")
	return validateURL(request.URL)
}

func validateURL(u *url.URL) error {
	if (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || len(u.String()) > 8192 {
		return errors.New("unsupported page URL")
	}
	if port := u.Port(); port != "" && port != "80" && port != "443" {
		return errors.New("unsupported page port")
	}
	if ip, err := netip.ParseAddr(u.Hostname()); err == nil && !publicIP(ip) {
		return errors.New("non-public address")
	}
	return nil
}

func publicDial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	if len(addresses) == 0 {
		return nil, errors.New("host has no public address")
	}
	for _, ip := range addresses {
		if !publicIP(ip) {
			return nil, errors.New("host resolves to a non-public address")
		}
	}
	dialer := net.Dialer{Timeout: 3 * time.Second}
	// Dial the checked IP so another DNS lookup cannot change the destination.
	for _, ip := range addresses {
		connection, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return connection, nil
		}
	}
	return nil, errors.New("could not connect to page")
}

var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("64:ff9b::/96"), netip.MustParsePrefix("64:ff9b:1::/48"),
}

func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	for _, prefix := range reserved {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}
