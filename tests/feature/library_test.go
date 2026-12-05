package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/tests"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"
	"net/url"
	"testing"
)

func TestLibraryRequiresLogin(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"/", "/?q=anything", "/items/42", "/items/42/file"} {
		client.Get(path).AssertRedirect("/login").AssertInertia("Auth").AssertDontSeeHTML(`class="saved-list"`)
	}
	client.GetJSON("/").AssertUnauthorized()
	client.Post("/items", url.Values{"url": {"https://example.com"}}).AssertRedirect("/login")
	client.AssertDatabaseCount("items", 0)
}

func TestLibraryRegistrationAndLogin(t *testing.T) {
	c := tests.New(t)
	c.Post("/register", url.Values{"name": {"Mason"}, "email": {"test@example.com"}, "password": {"long-password"}, "password_confirmation": {"long-password"}}).AssertRedirect("/")
	c.AssertDatabaseHas("users", db.Values{"email": "test@example.com"})
	c.Get("/").AssertOK().AssertInertia("Library").AssertProp("library.items", []any{})
	c.Post("/logout", nil).AssertRedirect("/login").AssertInertia("Auth").AssertProp("signedOut", true)
	c.Post("/login", url.Values{"email": {"test@example.com"}, "password": {"wrong"}}).AssertInvalid("email")
	c.Get("/?share=12345678-1234-1234-1234-123456789abc").AssertRedirect("/login")
	c.Post("/login", url.Values{"email": {"test@example.com"}, "password": {"long-password"}}).AssertRedirect("/?share=12345678-1234-1234-1234-123456789abc")
}
func TestLibraryCreatesLinksAndVideosAndValidatesInput(t *testing.T) {
	c := tests.New(t)
	u := c.Create(factories.User)
	c = c.ActingAs(&u)
	c.PostJSON("/items", map[string]any{"url": "https://example.com/article", "title": "Read this", "notes": "For next week"}).AssertStatus(201)
	c.AssertDatabaseHas("items", db.Values{"user_id": u.ID, "title": "Read this", "type": "link", "notes": "For next week"})
	c.PostJSON("/items", map[string]any{"url": "https://youtu.be/abc123"}).AssertStatus(201)
	c.AssertDatabaseHas("items", db.Values{"user_id": u.ID, "type": "video"})
	for _, link := range []string{"javascript:alert(1)", "file:///etc/passwd", "ftp://example.com/file", "not-a-url"} {
		c.PostJSON("/items", map[string]any{"url": link}).AssertInvalid("url")
	}
	c.PostJSON("/items", map[string]any{}).AssertInvalid("url")
	c.AssertDatabaseCount("items", 2)
}
func TestLibraryOwnershipAndEscaping(t *testing.T) {
	c := tests.New(t)
	owner := c.Create(factories.User)
	other := c.Create(factories.User)
	item := c.Create(factories.Item.State(func(_ *factory.Faker, i *models.Item) { i.UserID = owner.ID; i.Title = "<script>alert(1)</script>" }))
	c = c.ActingAs(&owner)
	c.Get(item.Href()).AssertOK().AssertDontSeeHTML("<script>alert(1)</script>").AssertInertia("Item").AssertProp("item.title", "<script>alert(1)</script>")
	c = c.ActingAs(&other)
	c.Get(item.Href()).AssertStatus(404)
	c.Get(item.FileURL()).AssertStatus(404)
	c.PatchJSON(item.Href(), map[string]any{"title": "Other person’s edit"}).AssertStatus(404)
	c.Delete(item.Href()).AssertStatus(404)
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "title": "<script>alert(1)</script>"})
}
func TestLibraryEditsSearchAndDeletion(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com", "title": "First article"}).AssertStatus(201)
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.From("/").Patch(item.Href(), url.Values{"title": {"Revised article"}, "notes": {"Find this phrase"}}).AssertRedirect("/")
	c.Get("/?q=Find%20this%20phrase").AssertInertia("Library").AssertProp("library.items.0.title", "Revised article")
	c.From("/").Patch(item.Href(), url.Values{"user_id": {"999"}, "path": {"/etc/passwd"}}).AssertRedirect("/")
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "user_id": user.ID, "path": nil})
	c.Delete(item.Href()).AssertRedirect("/")
	c.AssertDatabaseMissing("items", db.Values{"id": item.ID})
}

func TestLibraryIsOneListIncludingPreviouslyArchivedItems(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User)
	archived := c.Create(factories.Item.State(func(_ *factory.Faker, item *models.Item) {
		item.UserID = user.ID
		item.Title = "Previously archived"
		item.Archived = true
		item.Favorite = true
	}))
	c = c.ActingAs(&user)
	c.Get("/").AssertOK().AssertInertia("Library").AssertProp("library.items.0.title", "Previously archived").AssertProp("library.items.0.open_url", "https://example.com/article").AssertPropMissing("library.items.0.favorite").AssertPropMissing("library.items.0.archived")
	c.Get(archived.Href()).AssertOK().AssertDontSee("Add to favorites").AssertDontSee("Archive item")
	c.Get("/?view=archive&type=image").AssertOK().AssertSee("Previously archived")
}

func TestLibraryPagination(t *testing.T) {
	c := tests.New(t)
	u := c.Create(factories.User)
	for n := 1; n <= 26; n++ {
		i := models.Item{UserID: u.ID, Title: fmt.Sprintf("Article %02d", n), Type: "link", URL: new("https://example.com")}
		if err := model.Create(c.Context(), &i); err != nil {
			t.Fatal(err)
		}
	}
	c = c.ActingAs(&u)
	c.Get("/").AssertOK().AssertInertia("Library").AssertProp("library.items.0.title", "Article 26").AssertProp("library.items.23.title", "Article 03").AssertProp("library.pages", 2).AssertProp("library.next", "/?page=2")
	c.Get("/?page=2").AssertInertia("Library").AssertProp("library.items.0.title", "Article 02").AssertProp("library.items.1.title", "Article 01")
	c.Get("/?q=missing").AssertInertia("Library").AssertProp("library.items", []any{}).AssertProp("search", "missing")
}

func TestLibraryPrivateUploadsRangesAndDeletion(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	u := c.Create(factories.User)
	c = c.ActingAs(&u)
	c.Upload("/items", nil, webtest.FakeImage("files[]", "photo.png", 100, 100), webtest.File{Field: "files[]", Name: "notes.txt", Content: []byte("Private notes")}).AssertRedirect("/")
	c.AssertDatabaseCount("items", 2)
	image, err := model.Query[models.Item]().WhereEq("type", "image").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	file, err := model.Query[models.Item]().WhereEq("type", "file").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Disk("local").AssertExists(*image.Path).AssertExists(*file.Path)
	c.Get(image.Href()).AssertOK().AssertSee("photo.png")
	c.Get(image.FileURL()).AssertOK().AssertHeader("Content-Type", "image/png")
	c.WithHeader("Range", "bytes=0-9").Get(image.FileURL()).AssertStatus(206)
	c.Get(file.FileURL()).AssertOK().AssertHeader("Content-Disposition", `attachment; filename="notes.txt"`)
	other := c.Create(factories.User)
	c.ActingAs(&other).Get(image.FileURL()).AssertNotFound()
	c.Delete(image.Href()).AssertRedirect("/")
	c.Disk("local").AssertMissing(*image.Path).AssertExists(*file.Path)
	c.Upload("/items", nil, webtest.File{Field: "files[]", Name: "evil.php", Content: []byte("<?php evil();")}).AssertInvalid("files.0")
	c.AssertDatabaseCount("items", 1)
}
