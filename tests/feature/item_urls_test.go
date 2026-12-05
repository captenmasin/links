package feature_test

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
)

func TestItemPublicIDsBackfillExistingItems(t *testing.T) {
	index := slices.IndexFunc(migrations.All, func(m db.Migration) bool {
		return m.Name == "2026_12_05_000008_add_item_public_ids"
	})
	c := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Migrations = migrations.All[:index]
	}))
	owner := c.Create(factories.User)
	for _, title := range []string{"Existing article", "Another article"} {
		if err := db.Table("items").Insert(c.Context(), db.Values{
			"user_id": owner.ID, "title": title, "type": "link", "notes": "Keep my notes",
			"created_at": date.Now(c.Context()), "updated_at": date.Now(c.Context()),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(c.Context(), "PRAGMA defer_foreign_keys = ON"); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("uploads").Insert(c.Context(), db.Values{
		"user_id": -1, "key": "orphaned-upload", "name": "old.txt", "size": 1, "chunks": "[]",
		"created_at": date.Now(c.Context()), "updated_at": date.Now(c.Context()),
	}); err != nil {
		t.Fatal(err)
	}
	if err := migrations.All[index].Run(c.Context()); err != nil {
		t.Fatal(err)
	}
	items, err := model.Query[models.Item]().Get(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].PublicID == items[1].PublicID {
		t.Fatal("existing items must be preserved with distinct public IDs")
	}
	if err := migrations.All[index].Run(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("uploads", 1)
	for _, item := range items {
		if !regexp.MustCompile(`^[a-zA-Z0-9]{12}$`).MatchString(item.PublicID) {
			t.Fatalf("invalid backfilled public ID: %q", item.PublicID)
		}
		c.AssertDatabaseHas("items", db.Values{"id": item.ID, "public_id": item.PublicID})
		c.ActingAs(&owner).Get(item.Href()).AssertInertia("Item").AssertProp("item.notes", "Keep my notes")
	}
}

func TestItemPublicURLsAreGeneratedAndStable(t *testing.T) {
	c := tests.New(t)
	queuetest.New(c)
	owner := c.Create(factories.User)
	c = c.ActingAs(&owner)
	c.PostJSON("/items", map[string]any{"url": "https://example.com/public-id"}).AssertCreated()
	item, err := model.Query[models.Item]().WhereEq("user_id", owner.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9]{12}$`).MatchString(item.PublicID) {
		t.Fatalf("invalid public ID: %q", item.PublicID)
	}
	href := "/items/" + item.PublicID
	c.Get("/").AssertInertia("Library").AssertProp("library.items.0.href", href)
	c.Get(href).AssertInertia("Item").AssertProp("item.href", href).AssertProp("item.file_url", href+"/file")
	c.GetJSON(href+"/offline").AssertOK().AssertJSONPath("href", href)
	c.From(href).PatchJSON(href, map[string]any{"title": "Renamed"}).AssertRedirect(href)
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "public_id": item.PublicID, "title": "Renamed"})
	second := c.Create(factories.Item.State(func(_ *factory.Faker, i *models.Item) { i.UserID = owner.ID }))
	if second.PublicID == item.PublicID || second.PublicID == "" {
		t.Fatal("items must have distinct public IDs")
	}
	if _, err := model.Query[models.Item]().WhereEq("id", second.ID).Update(c.Context(), db.Values{"public_id": item.PublicID}); err == nil {
		t.Fatal("database allowed duplicate public IDs")
	}
}

func TestItemLegacyURLsRedirectAndRespectOwnership(t *testing.T) {
	c := tests.New(t)
	owner := c.Create(factories.User)
	other := c.Create(factories.User)
	item := c.Create(factories.Item.State(func(_ *factory.Faker, i *models.Item) {
		i.UserID = owner.ID
		i.ArticleText = new("An article to read.")
	}))
	legacy := fmt.Sprintf("/items/%d", item.ID)
	c.Get(item.Href()).AssertRedirect("/login")
	c = c.ActingAs(&owner)
	c.Get(legacy).AssertRedirect(item.Href()).AssertInertia("Item")
	c.Get(legacy + "/read").AssertRedirect(item.ReaderURL()).AssertInertia("Reader")
	c.Get("/items/missingPublicID").AssertNotFound()
	c.Get("/items/999999999999999999999999999").AssertNotFound()
	c = c.ActingAs(&other)
	for _, href := range []string{item.Href(), legacy} {
		c.Get(href).AssertNotFound()
		c.Get(href + "/file").AssertNotFound()
		c.Get(href + "/preview").AssertNotFound()
		c.Get(href + "/read").AssertNotFound()
		c.GetJSON(href + "/offline").AssertNotFound()
		c.PatchJSON(href, map[string]any{"title": "Not yours"}).AssertNotFound()
		c.Delete(href).AssertNotFound()
	}
}
