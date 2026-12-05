package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/tests"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/vite"
	"testing"
)

func TestInertiaPagesAndPrivateLiveProps(t *testing.T) {
	c := tests.New(t)
	queuetest.New(c)
	c.Get("/login").AssertInertia("Auth").AssertProp("register", false).AssertProp("user", nil)
	c.Get("/register").AssertInertia("Auth").AssertProp("register", true)
	c.Get("/forgot-password").AssertInertia("Password").AssertProp("reset", false)
	c.GetJSON("/library/events").AssertUnauthorized()
	c.Get("/downloads").AssertRedirect("/login")
	user := c.Create(factories.User)
	other := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/items", map[string]any{"url": "https://example.com/live", "title": "A live save"}).AssertStatus(201)
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Get("/").AssertInertia("Library").AssertProp("user.id", user.ID).AssertPropMissing("user.password").AssertPropMissing("library.items.0.notes")
	c.Get(item.Href()).AssertInertia("Item").AssertProp("item.title", "A live save").AssertPropMissing("item.path").AssertPropMissing("item.article_text")
	c.Get("/settings").AssertInertia("Settings").AssertProp("imports", []any{})
	c.Get("/downloads").AssertInertia("Offline")
	version, err := vite.From(c.Context()).ManifestHash()
	if err != nil {
		t.Fatal(err)
	}
	c.WithHeader("X-Inertia-Version", version).WithHeader("X-Inertia", "true").Get("/").AssertJSONPath("liveProps.library.listeners.0.channel.name", fmt.Sprintf("library.%d", user.ID)).AssertJSONPath("liveProps.library.listeners.0.channel.type", "private").AssertJSONPath("liveProps.library.listeners.0.events.0", "library.changed")
	c.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).WithHeader("X-Inertia-Partial-Component", "Library").WithHeader("X-Inertia-Partial-Data", "library").Get("/").AssertJSONPath("props.library.items.0.title", "A live save")
	c.WithHeader("X-Inertia-Partial-Component", "").WithHeader("X-Inertia-Partial-Data", "")
	c.ActingAs(&other).Get("/").AssertInertia("Library").AssertProp("library.items", []any{})
}

func TestLibraryRevisionTracksCommittedChangesForOnlyTheOwner(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User)
	other := c.Create(factories.User)
	revision := func(userID int64) int64 {
		value, err := db.Table("users").WhereEq("id", userID).Value[int64](c.Context(), "library_revision")
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	before := revision(user.ID)
	item := models.Item{UserID: user.ID, Title: "Saved", Type: "link", URL: new("https://example.com")}
	if err := model.Create(c.Context(), &item); err != nil {
		t.Fatal(err)
	}
	if revision(user.ID) <= before || revision(other.ID) != 0 {
		t.Fatal("save did not notify only its owner")
	}
	before = revision(user.ID)
	if _, err := model.Query[models.Item]().WhereEq("id", item.ID).Update(c.Context(), db.Values{"title": "Enriched preview", "processing": false}); err != nil {
		t.Fatal(err)
	}
	if revision(user.ID) <= before {
		t.Fatal("background update was missed")
	}
	before = revision(user.ID)
	if err := model.Delete(c.Context(), &item); err != nil {
		t.Fatal(err)
	}
	if revision(user.ID) <= before || revision(other.ID) != 0 {
		t.Fatal("delete did not notify only its owner")
	}
}
