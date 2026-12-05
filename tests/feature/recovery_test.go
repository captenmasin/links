package feature_test

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/url"
	"strings"
	"testing"
	"time"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/tests"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"
)

func TestPasswordRecovery(t *testing.T) {
	c := tests.New(t)
	emails := mailtest.New(c)
	user := c.Create(factories.User)
	c.Get("/forgot-password").AssertOK().AssertInertia("Password").AssertProp("reset", false)
	c.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("want one reset email, got %d", len(sent))
	}
	link, err := url.Parse(sent[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	c.Get(link.RequestURI()).AssertOK().AssertInertia("Password").AssertProp("reset", true).AssertProp("expired", false)
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	form := url.Values{"token": {token}, "email": {user.Email}, "password": {"new-password-123"}, "password_confirmation": {"new-password-123"}}
	c.Post("/reset-password", form).AssertRedirect("/login")
	c.Get(link.RequestURI()).AssertInertia("Password").AssertProp("expired", true)
	c.Post("/reset-password", form).AssertInvalid("email")
	c.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password-123"}}).AssertRedirect("/")
}
func TestPasswordRecoveryDoesNotRevealAccountsAndExpires(t *testing.T) {
	c := tests.New(t)
	emails := mailtest.New(c)
	user := c.Create(factories.User)
	c.Post("/forgot-password", url.Values{"email": {"missing@example.com"}}).AssertRedirect("/forgot-password").AssertSee("If that email has an account")
	if len(emails.Queued[auth.ResetPasswordEmail]()) != 0 {
		t.Fatal("sent email for nonexistent user")
	}
	c.Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirect("/forgot-password")
	sent := emails.Queued[auth.ResetPasswordEmail]()
	link, _ := url.Parse(sent[0].Mailable.URL)
	c.Travel(61 * time.Minute)
	c.Get(link.RequestURI()).AssertInertia("Password").AssertProp("expired", true)
}
func TestResumableUploadBoundariesOwnershipAndCompletion(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.PostJSON("/uploads", map[string]any{"name": "large.txt", "size": 150*1024*1024 + 1}).AssertInvalid("size")
	c.PostJSON("/uploads", map[string]any{"name": "../private.txt", "size": 10}).AssertInvalid("name")
	state := c.PostJSON("/uploads", map[string]any{"name": "notes.txt", "size": 11}).AssertCreated().JSON[models.Upload]()
	path := "/uploads/" + state.Key
	c.PostJSON(path+"/complete", map[string]any{}).AssertInvalid("files")
	c.WithHeader("Upload-Offset", "0").PatchBody(path, "application/octet-stream", []byte("Hello ")).AssertOK()
	c.GetJSON(path).AssertOK().AssertSee(`"offset":6`)
	c.WithHeader("Upload-Offset", "0").PatchBody(path, "application/octet-stream", []byte("Hello ")).AssertStatus(409)
	other := c.Create(factories.User)
	c.ActingAs(&other).GetJSON(path).AssertNotFound()
	c.ActingAs(&other).WithHeader("Upload-Offset", "6").PatchBody(path, "application/octet-stream", []byte("world")).AssertNotFound()
	c.ActingAs(&other).PostJSON(path+"/complete", map[string]any{}).AssertNotFound()
	c.WithHeader("Upload-Offset", "6").PatchBody(path, "application/octet-stream", []byte("world")).AssertOK()
	result := c.PostJSON(path+"/complete", map[string]any{"title": "My note", "notes": "Keep this"}).AssertCreated().JSON[struct {
		ID int64 `json:"id"`
	}]()
	c.AssertDatabaseHas("items", db.Values{"id": result.ID, "user_id": user.ID, "title": "My note", "notes": "Keep this", "size": 11})
	c.Get(fmt.Sprintf("/items/%d/file", result.ID)).AssertOK().AssertSee("Hello world")
	c.PostJSON(path+"/complete", map[string]any{}).AssertOK()
	c.AssertDatabaseCount("items", 1)
	queued.AssertPushedTimes[jobs.ProcessItem](1)
}
func TestResumableUploadDuplicateFilesAndCleanup(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	for _, name := range []string{"one.txt", "renamed.txt"} {
		state := c.PostJSON("/uploads", map[string]any{"name": name, "size": 5}).AssertCreated().JSON[models.Upload]()
		c.WithHeader("Upload-Offset", "0").PatchBody("/uploads/"+state.Key, "application/octet-stream", []byte("hello")).AssertOK()
		c.PostJSON("/uploads/"+state.Key+"/complete", map[string]any{}).AssertCreated()
	}
	c.AssertDatabaseCount("items", 1)
	c.Travel(25 * time.Hour)
	if err := jobs.CleanupUploads(c.Context()); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseCount("uploads", 0)
	c.AssertDatabaseCount("items", 1)
}
func TestLibraryExportAndImport(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(c)
	owner := c.Create(factories.User)
	original := c.Create(factories.Item.State(func(_ *factory.Faker, item *models.Item) {
		item.UserID = owner.ID
		item.Title = "Preserved title"
		item.Category = new("Reading")
		item.CategoryKey = new("reading")
		item.Tags = db.NewJSON([]string{"research"})
		item.TitleCustom = true
		item.URL = new("https://example.com/story")
		item.URLKey = new("unused-legacy-key")
		item.Notes = new("Source note")
		item.ArticleText = new("Saved article paragraphs.")
	}))
	c = c.ActingAs(&owner)
	c.Upload("/items", url.Values{"notes": {"File note"}}, webtest.File{Field: "files[]", Name: "hello.txt", Content: []byte("portable contents")}).AssertRedirect("/")
	exported := c.Get("/settings/export").AssertOK().AssertHeader("Content-Type", "application/zip").AssertHeader("Content-Disposition", `attachment; filename="stash-library.zip"`).AssertHeader("Cache-Control", "private, no-store")
	archive, err := zip.NewReader(bytes.NewReader([]byte(exported.Body)), int64(len(exported.Body)))
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.File) != 2 {
		t.Fatalf("want manifest and file, got %d", len(archive.File))
	}
	manifest, err := archive.Open("library.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(manifest)
	manifest.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte(`{"format":"stash","version":1}`)) {
		t.Fatal("export should identify itself as Stash")
	}
	other := c.Create(factories.User)
	c = c.ActingAs(&other)
	c.Upload("/settings/imports", nil, webtest.File{Field: "archive", Name: "library.zip", Content: []byte(exported.Body)}).AssertRedirect("/settings")
	transfer, err := model.Query[models.LibraryImport]().WhereEq("user_id", other.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	queued.AssertPushed(func(j queuetest.Job[jobs.ImportLibrary]) bool { return j.Job.ImportID == transfer.ID })
	c.Attempt(jobs.ImportLibrary{ImportID: transfer.ID}).AssertSucceeded()
	c.AssertDatabaseHas("library_imports", db.Values{"id": transfer.ID, "status": "complete", "imported": 2})
	c.AssertDatabaseHas("items", db.Values{"user_id": other.ID, "title": original.Title, "notes": "Source note", "title_custom": true, "article_text": "Saved article paragraphs.", "category": "Reading", "category_key": "reading"})
	c.Get("/?category=reading&tag=research").AssertInertia("Library").AssertProp("library.items.0.title", "Preserved title")
	restored, err := model.Query[models.Item]().WhereEq("user_id", other.ID).WhereEq("original_name", "hello.txt").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Get(restored.FileURL()).AssertOK().AssertSee("portable contents")
	c.ActingAs(&owner).GetJSON(fmt.Sprintf("/settings/imports/%d", transfer.ID)).AssertNotFound()
	c.Attempt(jobs.ImportLibrary{ImportID: transfer.ID}).AssertSucceeded()
	c.AssertDatabaseCount("items", 4)
	c.Upload("/settings/imports", nil, webtest.File{Field: "archive", Name: "again.zip", Content: []byte(exported.Body)}).AssertRedirect("/settings")
	again, err := model.Query[models.LibraryImport]().WhereEq("user_id", other.ID).OrderByDesc("id").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Attempt(jobs.ImportLibrary{ImportID: again.ID}).AssertSucceeded()
	c.AssertDatabaseHas("library_imports", db.Values{"id": again.ID, "status": "complete", "imported": 0, "skipped": 2})
	c.AssertDatabaseCount("items", 4)
}
func TestImportRejectsInvalidAndUnsafeArchives(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	var data bytes.Buffer
	archive := zip.NewWriter(&data)
	manifest, _ := archive.Create("library.jsonl")
	io.WriteString(manifest, "{\"format\":\"later\",\"version\":1}\n{\"title\":\"Bad\",\"url\":\"javascript:alert(1)\",\"type\":\"link\"}\n")
	archive.Close()
	c.Upload("/settings/imports", nil, webtest.File{Field: "archive", Name: "bad.zip", Content: data.Bytes()}).AssertRedirect("/settings")
	transfer, err := model.Query[models.LibraryImport]().WhereEq("user_id", user.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Attempt(jobs.ImportLibrary{ImportID: transfer.ID}).AssertFailed()
	c.AssertDatabaseCount("items", 0)
	if err := (jobs.ImportLibrary{ImportID: transfer.ID}).Failed(c.Context(), fmt.Errorf("invalid archive")); err != nil {
		t.Fatal(err)
	}
	c.AssertDatabaseHas("library_imports", db.Values{"id": transfer.ID, "status": "failed"})
}
func TestReaderOfflineSnapshotAndPreviewRetries(t *testing.T) {
	c := tests.New(t)
	queued := queuetest.New(c)
	owner := c.Create(factories.User)
	item := c.Create(factories.Item.State(func(_ *factory.Faker, i *models.Item) {
		i.UserID = owner.ID
		i.ArticleText = new("First paragraph.\n\n<script>untrusted</script>")
		i.PreviewError = new("Preview unavailable.")
	}))
	c = c.ActingAs(&owner)
	c.Get(item.ReaderURL()).AssertOK().AssertDontSeeHTML("<script>untrusted</script>").AssertInertia("Reader").AssertProp("article", *item.ArticleText)
	c.GetJSON(item.Href() + "/offline").AssertOK().AssertSee("First paragraph.").AssertDontSee("preview_path")
	c.PostJSON(item.PreviewURL(), map[string]any{}).AssertOK()
	c.PostJSON(item.PreviewURL(), map[string]any{}).AssertOK()
	queued.AssertPushedTimes[jobs.ProcessItem](1)
	c.AssertDatabaseHas("items", db.Values{"id": item.ID, "processing": true, "preview_error": nil})
	other := c.Create(factories.User)
	c.ActingAs(&other).Get(item.ReaderURL()).AssertNotFound()
	c.ActingAs(&other).GetJSON(item.Href() + "/offline").AssertNotFound()
	c.ActingAs(&other).PostJSON(item.PreviewURL(), map[string]any{}).AssertNotFound()
}

func TestLibraryImportsLegacyExport(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	owner := c.Create(factories.User)
	var content bytes.Buffer
	writer := zip.NewWriter(&content)
	manifest, err := writer.Create("library.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(manifest, "{\"format\":\"later\",\"version\":1}\n{\"title\":\"Before the rename\",\"url\":\"https://example.com/old-export\",\"type\":\"link\"}\n"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	c = c.ActingAs(&owner)
	c.Upload("/settings/imports", nil, webtest.File{Field: "archive", Name: "later-library.zip", Content: content.Bytes()}).AssertRedirect("/settings")
	transfer, err := model.Query[models.LibraryImport]().WhereEq("user_id", owner.ID).First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Attempt(jobs.ImportLibrary{ImportID: transfer.ID}).AssertSucceeded()
	c.AssertDatabaseHas("items", db.Values{"user_id": owner.ID, "title": "Before the rename", "url": "https://example.com/old-export"})
	c.AssertDatabaseHas("library_imports", db.Values{"id": transfer.ID, "status": "complete", "imported": 1})
}
