package feature_test

import (
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestItemLabelsCreateEditFilterAndSearch(t *testing.T) {
	c := tests.New(t)
	queuetest.New(c)
	user := c.Create(factories.User)
	other := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com/labels", "category": "  Work  ", "tags": []string{"#Go", "go", "Read later"}}).AssertStatus(201)
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if item.Category == nil || *item.Category != "Work" || item.CategoryKey == nil || *item.CategoryKey != "work" || !reflect.DeepEqual(item.Tags.V, []string{"go", "read later"}) {
		t.Fatal("labels were not normalized")
	}
	c.ActingAs(&other).PostJSON("/items", map[string]any{"url": "https://example.com/private", "category": "Private", "tags": []string{"secret"}}).AssertStatus(201)
	c.Get("/?category=WORK&tag=go").AssertInertia("Library").AssertProp("library.items.0.id", item.ID).AssertProp("library.labels.categories.0.label", "Work").AssertPropMissing("library.labels.categories.1").AssertProp("library.labels.tags", []string{"go", "read later"})
	c.Get("/?q=read%20later").AssertInertia("Library").AssertProp("library.items.0.id", item.ID)
	c.Get("/?category=private").AssertInertia("Library").AssertProp("library.items", []any{})
	c.ActingAs(&other).PatchJSON(item.Href(), map[string]any{"category": "Stolen"}).AssertNotFound()
	c.WithHeader("Referer", "/").PatchJSON(item.Href(), map[string]any{"category": "Personal", "tags": []string{"Rust"}}).AssertRedirect("/")
	fakeMetadata(c.Context(), `<title>Enriched page</title><meta name="description" content="A page description">`)
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	c.Get(item.Href()).AssertInertia("Item").AssertProp("item.category", "Personal").AssertProp("item.tags", []string{"rust"}).AssertProp("item.title", "Enriched page")
	c.Get("/?category=work&tag=go").AssertInertia("Library").AssertProp("library.items", []any{})
	c.Get("/?q=rust").AssertInertia("Library").AssertProp("library.items.0.id", item.ID)
	c.Get(item.Href()+"/offline").AssertOK().AssertJSONPath("category", "Personal").AssertJSONPath("tags", []string{"rust"})
	c.WithHeader("Referer", "/").PatchJSON(item.Href(), map[string]any{"notes": "Keep labels"}).AssertRedirect("/")
	c.Get(item.Href()).AssertInertia("Item").AssertProp("item.tags", []string{"rust"})
	c.WithHeader("Referer", "/").PatchJSON(item.Href(), map[string]any{"category": nil, "tags": []string{}, "notes": ""}).AssertRedirect("/")
	c.Get(item.Href()).AssertInertia("Item").AssertProp("item.category", nil).AssertProp("item.tags", []string{}).AssertProp("item.notes", nil)
}

func TestItemLabelsValidateLimits(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com", "category": strings.Repeat("a", 81)}).AssertInvalid("category")
	c.PostJSON("/items", map[string]any{"url": "https://example.com", "tags": []string{strings.Repeat("a", 41)}}).AssertInvalid("tags.0")
	c.PostJSON("/items", map[string]any{"url": "https://example.com", "tags": make([]string, 21)}).AssertInvalid("tags")
	c.AssertDatabaseCount("items", 0)
}

func TestItemLabelsOnMultipartAndResumableUploads(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.Upload("/items", url.Values{"category": {"Reference"}, "tags[]": {"Research", "Files"}}, webtest.File{Field: "files[]", Name: "notes.txt", Content: []byte("Tagged file")}).AssertRedirect("/")
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Get(item.Href()).AssertInertia("Item").AssertProp("item.category", "Reference").AssertProp("item.tags", []string{"files", "research"})
	c.Get("/?category=reference").AssertInertia("Library").AssertProp("library.items.0.id", item.ID).AssertProp("library.items.0.has_file", true).AssertProp("library.items.0.extension", "TXT").AssertProp("library.items.0.file_url", item.FileURL())
	started := c.PostJSON("/uploads", map[string]any{"name": "chunk.txt", "size": 5}).AssertStatus(201).JSON[struct {
		Key string `json:"key"`
	}]()
	path := "/uploads/" + started.Key
	c.WithHeader("Upload-Offset", "0").PatchBody(path, "application/octet-stream", []byte("hello")).AssertOK()
	completed := c.PostJSON(path+"/complete", map[string]any{"category": "Uploads", "tags": []string{"#New"}}).AssertStatus(201).JSON[struct {
		ID int64 `json:"id"`
	}]()
	c.Get(fmt.Sprintf("/items/%d", completed.ID)).AssertInertia("Item").AssertProp("item.category", "Uploads").AssertProp("item.tags", []string{"new"})
	c.AssertDatabaseHas("items", db.Values{"id": completed.ID, "category_key": "uploads"})
}

func TestItemLabelsKeepPaginationFilters(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User)
	for n := 0; n < 25; n++ {
		item := models.Item{UserID: user.ID, Title: "Research", Type: "link", URL: new(fmt.Sprintf("https://example.com/%d", n)), Category: new("Reading"), CategoryKey: new("reading"), Tags: db.NewJSON([]string{"books"})}
		if err := model.Create(c.Context(), &item); err != nil {
			t.Fatal(err)
		}
	}
	c.ActingAs(&user).Get("/?q=Research&category=reading&tag=books").AssertInertia("Library").AssertProp("library.next", "/?category=reading&page=2&q=Research&tag=books")
}
