package feature_test

import (
	"app/database/factories"
	"app/jobs"
	"app/linkmeta"
	"app/models"
	"app/services"
	"app/tests"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"
)

type metadataTransport func(*http.Request) (*http.Response, error)

func (f metadataTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fakeMetadata(ctx context.Context, html string) {
	services.From(ctx).LinkMetadata = &linkmeta.Fetcher{Client: &http.Client{Transport: metadataTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Request: r, Header: http.Header{"Content-Type": {"text/html"}}, Body: io.NopCloser(strings.NewReader(html))}, nil
	})}}
}

func TestItemSavesImmediatelyAndQueuesMetadata(t *testing.T) {
	c := tests.New(t)
	queued := queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com/story"}).AssertStatus(201)
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if item.Title != "example.com" || !item.Processing {
		t.Fatal("save must not wait for metadata")
	}
	queued.AssertPushed(func(j queuetest.Job[jobs.ProcessItem]) bool {
		return j.Job.ItemID == item.ID && j.Queue == "previews"
	})
	fakeMetadata(c.Context(), `<title>Actual &amp; readable title</title><meta property="og:description" content="Useful description"><meta property="og:site_name" content="Example magazine"><body><article><p>`+strings.Repeat("Saffron submarines are searchable only in this article body. ", 20)+`</p></article>`)
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "title": "Actual & readable title", "description": "Useful description", "site_name": "Example magazine", "processing": false})
	c.Get("/?q=Saffron").AssertInertia("Library").AssertProp("library.items.0.title", "Actual & readable title")
	c.Get(item.ReaderURL()).AssertSee("Saffron submarines")
	c.GetJSON(fmt.Sprintf("/items/updates?ids=%d", item.ID)).AssertOK().AssertSee("Actual & readable title").AssertDontSee("article_text")
}

func TestItemRefreshReplacesTruncatedArticle(t *testing.T) {
	c := tests.New(t)
	queuetest.New(c)
	user := c.Create(factories.User)
	item := models.Item{UserID: user.ID, Title: "Saved story", Type: "link", URL: new("https://example.com/story"), ArticleText: new("Unrelated navigation")}
	if err := model.Create(c.Context(), &item); err != nil {
		t.Fatal(err)
	}
	c = c.ActingAs(&user)
	opening := strings.TrimSpace(strings.Repeat("The developers designed sprawling levels before discovering the console's memory constraints. ", 8))
	ending := "They still produced memorable levels within those limitations."
	fakeMetadata(c.Context(), `<html><head><title>Saved story</title><script>`+strings.Repeat(" ", 1100000)+`</script></head><body><nav>Unrelated navigation</nav><article><p>`+opening+`</p><div data-jwp-carousel><p>Latest Videos</p></div><p>`+ending+`</p></article></body></html>`)

	c.PostJSON(item.PreviewURL(), map[string]any{}).AssertOK()
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	article := opening + "\n\n" + ending
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "article_text": article, "processing": false})
	c.Get(item.ReaderURL()).AssertOK().AssertInertia("Reader").AssertProp("article", article)
	c.GetJSON(item.Href() + "/offline").AssertOK().AssertSee(ending).AssertDontSee("Unrelated navigation").AssertDontSee("Latest Videos")
}

func TestItemMetadataPreservesCustomAndConcurrentEdits(t *testing.T) {
	c := tests.New(t)
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com", "title": "My own title"}).AssertStatus(201)
	item, _ := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	fakeMetadata(c.Context(), `<title>Publisher title</title><meta name="description" content="Page description">`)
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "title": "My own title", "description": "Page description"})
	_, _ = model.Query[models.Item]().WhereEq("id", item.ID).Update(c.Context(), db.Values{"processing": true, "title_custom": false})
	services.From(c.Context()).LinkMetadata.Client.Transport = metadataTransport(func(r *http.Request) (*http.Response, error) {
		c.PatchJSON(item.Href(), map[string]any{"title": "Edited during fetch", "notes": "Keep my notes"}).AssertRedirect("/")
		return &http.Response{StatusCode: 200, Request: r, Header: http.Header{"Content-Type": {"text/html"}}, Body: io.NopCloser(strings.NewReader(`<title>Fetched title</title>`))}, nil
	})
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "title": "Edited during fetch", "notes": "Keep my notes"})
	c.Attempt(jobs.ProcessItem{ItemID: item.ID + 9999}).AssertSucceeded()
}

func TestItemDuplicatesAreScopedToTheOwner(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com?utm_source=mail#top"}).AssertStatus(201)
	c.PostJSON("/items", map[string]any{"url": "https://EXAMPLE.com/"}).AssertStatus(201).AssertSee("Already saved.")
	c.Upload("/items", nil, webtest.File{Field: "files[]", Name: "one.txt", Content: []byte("same contents")}).AssertRedirect("/")
	c.Upload("/items", nil, webtest.File{Field: "files[]", Name: "renamed.txt", Content: []byte("same contents")}).AssertRedirect("/")
	c.AssertDatabaseCount("items", 2)
	queued.AssertPushedTimes[jobs.ProcessItem](2)
	other := c.Create(factories.User)
	c = c.ActingAs(&other)
	c.PostJSON("/items", map[string]any{"url": "https://example.com/"}).AssertStatus(201)
	c.Upload("/items", nil, webtest.File{Field: "files[]", Name: "two.txt", Content: []byte("same contents")}).AssertRedirect("/")
	c.AssertDatabaseCount("items", 4)
	first, _ := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	c.GetJSON(fmt.Sprintf("/items/updates?ids=%d", first.ID)).AssertOK().AssertDontSee("example.com")
	c.Get(first.PreviewURL()).AssertNotFound()
	c.GetJSON("/items/updates?ids=not-an-id").AssertInvalid("ids")
}

func TestItemFetchFailureKeepsTheSavedLink(t *testing.T) {
	c := tests.New(t)
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com"}).AssertStatus(201)
	item, _ := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	services.From(c.Context()).LinkMetadata.Client.Transport = metadataTransport(func(r *http.Request) (*http.Response, error) { return nil, fmt.Errorf("site unavailable") })
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertFailed()
	if err := (jobs.ProcessItem{ItemID: item.ID}).Failed(c.Context(), fmt.Errorf("unavailable")); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "title": "example.com", "processing": false})
	c.Get("/").AssertOK().AssertSee("example.com")
}

func TestItemRefreshQueuesExistingItemsWithoutChangingTitles(t *testing.T) {
	c := tests.New(t)
	queued := queuetest.New(c)
	user := c.Create(factories.User)
	a := models.Item{UserID: user.ID, Title: "My existing title", Type: "link", URL: new("https://example.com")}
	b := models.Item{UserID: user.ID, Title: "other.example.com", Type: "link", URL: new("https://other.example.com")}
	for _, item := range []*models.Item{&a, &b} {
		if err := model.Create(c.Context(), item); err != nil {
			t.Fatal(err)
		}
	}
	c.Command("items:refresh").AssertSuccessful()
	queued.AssertPushedTimes[jobs.ProcessItem](2)
	c.AssertDatabaseHas("items", db.Values{"id": a.ID, "title": "My existing title", "title_custom": true, "processing": true})
	c.AssertDatabaseHas("items", db.Values{"id": b.ID, "title_custom": false})
}

func TestItemPreviewRequiresLogin(t *testing.T) {
	c := tests.New(t)
	c.Get("/items/42/preview").AssertRedirect("/login")
	c.GetJSON("/items/updates?ids=42").AssertUnauthorized()
}

func TestItemUploadPreviewIsPrivateAndDeletedWithItem(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.Upload("/items", nil, webtest.FakeImage("files[]", "photo.png", 1200, 600)).AssertRedirect("/")
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	item, err = model.Find[models.Item](c.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if item.PreviewPath == nil || item.Processing {
		t.Fatal("missing processed preview")
	}
	c.Disk("local").AssertExists(*item.PreviewPath)
	c.Get(item.PreviewURL()).AssertOK().AssertHeader("Content-Type", "image/jpeg").AssertHeader("Cache-Control", "private, no-store")
	c.Get("/").AssertSee(item.PreviewURL())
	other := c.Create(factories.User)
	c.ActingAs(&other).Get(item.PreviewURL()).AssertNotFound()
	c.Delete(item.Href()).AssertRedirect("/")
	c.Disk("local").AssertMissing(*item.Path).AssertMissing(*item.PreviewPath)
}

func TestItemDurableQueueIsProcessedByServerTick(t *testing.T) {
	c := tests.New(t, laraveltest.Queue("database"))
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	fakeMetadata(c.Context(), `<title>Durable background title</title>`)
	c.PostJSON("/items", map[string]any{"url": "https://example.com"}).AssertStatus(201)
	c.AssertDatabaseCount("jobs", 1)
	c.AssertDatabaseHas("items", db.Values{"user_id": user.ID, "title": "example.com", "processing": true})
	if err := c.Tick("preview-worker-1"); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("jobs", 0)
	c.AssertDatabaseHas("items", db.Values{"user_id": user.ID, "title": "Durable background title", "processing": false})
}

func TestItemLargeUploadsSupportStreamingRanges(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	content := []byte(strings.Repeat("streamed contents\n", 600000))
	c.Upload("/items", nil, webtest.File{Field: "files[]", Name: "large.txt", Content: content}).AssertRedirect("/")
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.WithHeader("Range", "bytes=0-15").Get(item.FileURL()).AssertStatus(206).AssertHeader("Content-Range", fmt.Sprintf("bytes 0-15/%d", len(content)))
}

func TestItemOpenGraphImageIsCachedAndMetadataEscaped(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com/article"}).AssertStatus(201)
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	png, err := os.ReadFile("../../public/icons/icon-192-mono.png")
	if err != nil {
		t.Fatal(err)
	}
	services.From(c.Context()).LinkMetadata.Client.Transport = metadataTransport(func(r *http.Request) (*http.Response, error) {
		contentType := "text/html"
		data := []byte(`<title>&lt;script&gt;alert(1)&lt;/script&gt;</title><meta property="og:image" content="/og.png"><meta property="og:description" content="&lt;b&gt;Untrusted description&lt;/b&gt;">`)
		if r.URL.Path == "/og.png" {
			contentType = "image/png"
			data = png
		}
		return &http.Response{StatusCode: 200, Request: r, Header: http.Header{"Content-Type": {contentType}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	item, err = model.Find[models.Item](c.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if item.PreviewPath == nil {
		t.Fatal("OG image was not cached")
	}
	c.Disk("local").AssertExists(*item.PreviewPath)
	c.Get("/").AssertDontSeeHTML("<script>alert(1)</script>").AssertInertia("Library").AssertProp("library.items.0.preview_url", item.PreviewURL()).AssertProp("library.items.0.title", "<script>alert(1)</script>")
	c.Get(item.PreviewURL()).AssertOK().AssertHeader("Content-Type", "image/jpeg")
}
