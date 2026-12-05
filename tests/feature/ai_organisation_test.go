package feature_test

import (
	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
	"fmt"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
)

func registerAIUser(t *testing.T, c *laraveltest.Client) models.User {
	t.Helper()
	c.Post("/register", url.Values{"name": {"AI owner"}, "email": {"ai@example.test"}, "password": {"long-password"}, "password_confirmation": {"long-password"}}).AssertRedirect("/")
	user, err := model.Query[models.User]().WhereEq("email", "ai@example.test").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func aiResponse(text string) httpclienttest.Answer {
	return httpclienttest.JSON(map[string]any{
		"status": "completed",
		"output": []any{map[string]any{"type": "message", "content": []any{map[string]any{"type": "output_text", "text": text}}}},
	})
}

func TestAISettingsEncryptKeyPreserveReplaceAndRemove(t *testing.T) {
	c := tests.New(t)
	user := registerAIUser(t, c)
	other := c.Create(factories.User)
	c.Patch("/settings/ai", url.Values{"api_key": {"sk-private-key"}, "model": {"gpt-4.1-mini"}, "enabled": {"1"}}).AssertRedirect("/settings")
	saved, err := model.Find[models.User](c.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.AIAPIKey == nil || saved.AIAPIKey.Value != "sk-private-key" || !saved.AIEnabled {
		t.Fatal("AI configuration was not saved")
	}
	raw, err := db.Table("users").WhereEq("id", user.ID).Value[string](c.Context(), "ai_api_key")
	if err != nil || strings.Contains(raw, "sk-private-key") || raw == "" {
		t.Fatal("API key was not encrypted")
	}
	c.Get("/settings").AssertDontSee("sk-private-key").AssertInertia("Settings").AssertProp("ai.has_key", true).AssertProp("ai.enabled", true).AssertPropMissing("ai.api_key")
	c.Patch("/settings/ai", url.Values{"model": {"gpt-4.1"}}).AssertRedirect("/settings")
	c.Get("/settings").AssertInertia("Settings").AssertProp("ai.has_key", true).AssertProp("ai.enabled", false).AssertProp("ai.model", "gpt-4.1")
	c.Patch("/settings/ai", url.Values{"api_key": {"sk-replacement"}, "model": {"gpt-4.1-mini"}, "enabled": {"1"}}).AssertRedirect("/settings")
	saved, err = model.Find[models.User](c.Context(), user.ID)
	if err != nil || saved.AIAPIKey.Value != "sk-replacement" {
		t.Fatal("key was not replaced")
	}
	c.ActingAs(&other).Get("/settings").AssertInertia("Settings").AssertProp("ai.has_key", false).AssertProp("ai.enabled", false)
	c.ActingAs(&other).Delete("/settings/ai").AssertRedirect("/settings")
	c.Get("/settings").AssertInertia("Settings").AssertProp("ai.has_key", true)
	c.Delete("/settings/ai").AssertRedirect("/settings")
	c.Get("/settings").AssertInertia("Settings").AssertProp("ai.has_key", false).AssertProp("ai.enabled", false)
}

func TestAISettingsValidateAndRequireAuthentication(t *testing.T) {
	c := tests.New(t)
	c.Patch("/settings/ai", nil).AssertRedirect("/login")
	c.Delete("/settings/ai").AssertRedirect("/login")
	registerAIUser(t, c)
	c.PatchJSON("/settings/ai", map[string]any{"model": "gpt-4.1-mini", "enabled": true}).AssertInvalid("api_key")
	c.Patch("/settings/ai", url.Values{"api_key": {"sk-do-not-flash"}, "model": {"bad model"}}).
		AssertInvalid("model").AssertSessionMissing("_old_input.api_key")
	c.PatchJSON("/settings/ai", map[string]any{"api_key": "key with spaces", "model": "gpt-4.1-mini"}).AssertInvalid("api_key")
	c.Get("/settings").AssertDontSee("sk-do-not-flash").AssertInertia("Settings").AssertProp("ai.has_key", false)
}

func TestAIOrganisationUsesEnrichedContentAndUpdatesLiveLabels(t *testing.T) {
	c := tests.New(t)
	queued := queuetest.New(c)
	user := registerAIUser(t, c)
	c.PatchJSON("/settings/ai", map[string]any{"api_key": "sk-owner-key", "model": "gpt-4.1-mini", "enabled": true}).AssertRedirect("/settings")
	other := c.Create(factories.User)
	private := models.Item{UserID: other.ID, Title: "Other account", Type: "link", Category: new("Private taxonomy")}
	if err := model.Create(c.Context(), &private); err != nil {
		t.Fatal(err)
	}
	api := httpclienttest.New(c).Respond("api.openai.com/v1/responses", aiResponse(`{"category":"  Development  ","tags":["#Go","go","Web Apps"]}`))
	c.PostJSON("/items", map[string]any{"url": "https://example.com/story?token=secret#private", "notes": "Learn about Go"}).AssertStatus(201)
	item, err := model.Query[models.Item]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	fakeMetadata(c.Context(), `<title>Building Go apps</title><meta name="description" content="Go web development">`)
	c.Attempt(jobs.ProcessItem{ItemID: item.ID}).AssertSucceeded()
	queued.AssertPushed(func(j queuetest.Job[jobs.OrganiseItem]) bool { return j.Job.ItemID == item.ID })
	c.Attempt(jobs.OrganiseItem{ItemID: item.ID}).AssertSucceeded()
	c.Attempt(jobs.OrganiseItem{ItemID: item.ID}).AssertSucceeded()
	api.AssertSentCount(1)
	api.AssertSent(func(r *httpclienttest.Request) bool {
		body := r.Data()
		input, _ := body["input"].(string)
		return r.HasHeader("Authorization", "Bearer sk-owner-key") && body["store"] == false && body["model"] == "gpt-4.1-mini" &&
			strings.Contains(input, "Building Go apps") && strings.Contains(input, "Learn about Go") &&
			!strings.Contains(input, "token=secret") && !strings.Contains(input, "Private taxonomy")
	})
	item, err = model.Find[models.Item](c.Context(), item.ID)
	if err != nil || item.Category == nil || *item.Category != "Development" || *item.CategoryKey != "development" || !reflect.DeepEqual(item.Tags.V, []string{"go", "web apps"}) || !item.AIOrganised {
		t.Fatalf("unexpected organised item: %+v (%v)", item, err)
	}
	c.Get("/?category=development&tag=go").AssertInertia("Library").AssertProp("library.items.0.id", item.ID)
}

func TestAIOrganisationRunsThroughTheDurableServerQueue(t *testing.T) {
	c := tests.New(t, laraveltest.Queue("database"))
	user := registerAIUser(t, c)
	c.PatchJSON("/settings/ai", map[string]any{"api_key": "sk-owner-key", "model": "gpt-4.1-mini", "enabled": true}).AssertRedirect("/settings")
	fakeMetadata(c.Context(), `<title>Go development</title>`)
	api := httpclienttest.New(c).Respond("api.openai.com/*", aiResponse(`{"category":"Development","tags":["go"]}`))
	c.PostJSON("/items", map[string]any{"url": "https://example.com/queue"}).AssertStatus(201)
	for range 2 {
		if err := c.Tick("preview-worker-1"); err != nil {
			t.Fatal(err)
		}
	}
	c.AssertDatabaseCount("jobs", 0)
	c.AssertDatabaseHas("items", db.Values{"user_id": user.ID, "category": "Development", "ai_organised": true, "processing": false})
	api.AssertSentCount(1)
}

func TestAIOrganisationReleasesOverlappingJobsBeforeCallingOpenAI(t *testing.T) {
	c := tests.New(t)
	user := registerAIUser(t, c)
	c.PatchJSON("/settings/ai", map[string]any{"api_key": "sk-owner-key", "model": "gpt-4.1-mini", "enabled": true}).AssertRedirect("/settings")
	item := models.Item{UserID: user.ID, Title: "Go development", Type: "file"}
	if err := model.Create(c.Context(), &item); err != nil {
		t.Fatal(err)
	}
	api := httpclienttest.New(c)
	lock := cache.Lock(fmt.Sprintf("organise-item:%d", item.ID), time.Minute)
	acquired, err := lock.Acquire(c.Context())
	if err != nil || !acquired {
		t.Fatal("could not simulate an overlapping job")
	}
	defer lock.Release(c.Context())
	c.Attempt(jobs.OrganiseItem{ItemID: item.ID}).AssertReleasedAfter(5 * time.Second)
	api.AssertNothingSent()
}

func TestAIOrganisationPreservesManualLabelsAndConcurrentEdits(t *testing.T) {
	for _, during := range []string{"none", "edit", "remove key", "delete item"} {
		t.Run(during, func(t *testing.T) {
			c := tests.New(t)
			user := registerAIUser(t, c)
			c.PatchJSON("/settings/ai", map[string]any{"api_key": "sk-key", "model": "gpt-4.1-mini", "enabled": true}).AssertRedirect("/settings")
			item := models.Item{UserID: user.ID, Title: "Go app", Type: "file", Category: new("My category")}
			if err := model.Create(c.Context(), &item); err != nil {
				t.Fatal(err)
			}
			httpclienttest.New(c).Respond("api.openai.com/*", httpclienttest.AnswerFunc(func(r *httpclienttest.Request) httpclienttest.Answer {
				switch during {
				case "edit":
					c.WithHeader("Referer", "/").PatchJSON(item.Href(), map[string]any{"category": nil, "tags": []string{"handpicked"}}).AssertRedirect("/")
				case "remove key":
					c.Delete("/settings/ai").AssertRedirect("/settings")
				case "delete item":
					c.Delete(item.Href()).AssertRedirect("/")
				}
				return aiResponse(`{"category":"Development","tags":["go"]}`)
			}))
			c.Attempt(jobs.OrganiseItem{ItemID: item.ID}).AssertSucceeded()
			if during == "delete item" {
				c.AssertDatabaseMissing("items", db.Values{"id": item.ID})
				return
			}
			fresh, err := model.Find[models.Item](c.Context(), item.ID)
			if err != nil {
				t.Fatal(err)
			}
			switch during {
			case "none":
				if *fresh.Category != "My category" || !reflect.DeepEqual(fresh.Tags.V, []string{"go"}) {
					t.Fatal("existing category was overwritten")
				}
			case "edit":
				if fresh.Category != nil || !reflect.DeepEqual(fresh.Tags.V, []string{"handpicked"}) {
					t.Fatal("concurrent edit was overwritten")
				}
			case "remove key":
				if fresh.AIOrganised || len(fresh.Tags.V) != 0 {
					t.Fatal("removed key still applied labels")
				}
			}
		})
	}
}

func TestAIOrganisationSkipsDisabledDeletedAndManuallyEditedItems(t *testing.T) {
	c := tests.New(t)
	user := registerAIUser(t, c)
	api := httpclienttest.New(c)
	item := models.Item{UserID: user.ID, Title: "Disabled", Type: "file"}
	if err := model.Create(c.Context(), &item); err != nil {
		t.Fatal(err)
	}
	c.Attempt(jobs.OrganiseItem{ItemID: item.ID}).AssertSucceeded()
	c.PatchJSON("/settings/ai", map[string]any{"api_key": "sk-key", "model": "gpt-4.1-mini", "enabled": true}).AssertRedirect("/settings")
	c.WithHeader("Referer", "/").PatchJSON(item.Href(), map[string]any{"category": "Manual"}).AssertRedirect("/")
	c.Attempt(jobs.OrganiseItem{ItemID: item.ID}).AssertSucceeded()
	c.Attempt(jobs.OrganiseItem{ItemID: item.ID + 9999}).AssertSucceeded()
	api.AssertNothingSent()
}

func TestAIOrganisationRejectsFailuresWithoutLosingTheItem(t *testing.T) {
	for _, response := range []struct {
		name   string
		answer httpclienttest.Answer
	}{
		{"unauthorised", httpclienttest.JSON(map[string]string{"error": "sk-secret"}).WithStatus(401)},
		{"rate limited", httpclienttest.Status(429)},
		{"connection", httpclienttest.FailedConnection()},
		{"malformed", aiResponse(`not JSON`)},
		{"missing tags", aiResponse(`{"category":"Development"}`)},
		{"oversized", aiResponse(fmt.Sprintf(`{"category":%q,"tags":[]}`, strings.Repeat("x", 81)))},
		{"incomplete", httpclienttest.JSON(map[string]string{"status": "incomplete"})},
	} {
		t.Run(response.name, func(t *testing.T) {
			c := tests.New(t)
			user := registerAIUser(t, c)
			c.PatchJSON("/settings/ai", map[string]any{"api_key": "sk-secret", "model": "gpt-4.1-mini", "enabled": true}).AssertRedirect("/settings")
			item := models.Item{UserID: user.ID, Title: "Keep me", Type: "file"}
			if err := model.Create(c.Context(), &item); err != nil {
				t.Fatal(err)
			}
			httpclienttest.New(c).Respond("api.openai.com/*", response.answer)
			c.Attempt(jobs.OrganiseItem{ItemID: item.ID}).AssertFailed()
			if err := (jobs.OrganiseItem{ItemID: item.ID}).Failed(c.Context(), fmt.Errorf("sk-secret")); err != nil {
				t.Fatal(err)
			}
			c.Get(item.Href()).AssertDontSee("sk-secret").AssertInertia("Item").AssertProp("item.title", "Keep me").AssertProp("item.category", nil)
			c.AssertDatabaseHas("items", db.Values{"id": item.ID, "ai_organised": false, "processing": false})
		})
	}
}
