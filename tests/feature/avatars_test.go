package feature_test

import (
	"app/database/factories"
	"app/models"
	"app/tests"
	"bytes"
	"image/jpeg"
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"
)

func TestAvatarUploadReplacementAndRemoval(t *testing.T) {
	c := tests.New(t)
	c.Post("/register", url.Values{"name": {"Mason"}, "email": {"avatar@example.test"}, "password": {"long-password"}, "password_confirmation": {"long-password"}}).AssertRedirect("/")
	user, err := model.Query[models.User]().WhereEq("email", "avatar@example.test").First(c.Context())
	if err != nil {
		t.Fatal(err)
	}
	c.Get("/settings/avatar").AssertNotFound()
	c.Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "photo.png", 1200, 800)).AssertRedirect("/settings")
	saved, err := model.Find[models.User](c.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Avatar == nil {
		t.Fatal("profile photo was not saved")
	}
	firstURL := saved.AvatarURL()
	c.Upload("/settings/avatar", nil, webtest.File{Field: "avatar", Name: "broken.jpg", Content: []byte("not a photo")}).AssertInvalid("avatar")
	c.Get("/settings").AssertInertia("Settings").AssertProp("user.avatar_url", firstURL).AssertPropMissing("user.avatar")
	response := c.Get(firstURL).AssertOK().AssertHeader("Content-Type", "image/jpeg").AssertHeader("Cache-Control", "private, no-store")
	config, err := jpeg.DecodeConfig(bytes.NewReader([]byte(response.Body)))
	if err != nil || config.Width != 640 || config.Height > 640 {
		t.Fatalf("unexpected profile photo: %+v, %v", config, err)
	}
	c.Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "replacement.png", 800, 1200)).AssertRedirect("/settings")
	saved, err = model.Find[models.User](c.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.AvatarURL() == firstURL {
		t.Fatal("replacement did not change photo URL")
	}
	c.Delete("/settings/avatar").AssertRedirect("/settings")
	c.Get("/settings/avatar").AssertNotFound()
	c.Get("/settings").AssertInertia("Settings").AssertProp("user.avatar_url", "")
}

func TestAvatarUploadSizeLimit(t *testing.T) {
	c := tests.New(t)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	file := webtest.FakeImage("avatar", "photo.png", 64, 64)
	file.Content = append(file.Content, make([]byte, (10<<20)-len(file.Content))...)
	c.Upload("/settings/avatar", nil, file).AssertRedirect("/settings")
	saved, err := model.Find[models.User](c.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Avatar == nil {
		t.Fatal("10 MB profile photo was not saved")
	}
	file.Content = append(file.Content, 0)
	c.Upload("/settings/avatar", nil, file).AssertInvalid("avatar")
}

func TestAvatarBelongsOnlyToTheSignedInAccount(t *testing.T) {
	c := tests.New(t)
	c.Post("/register", url.Values{"name": {"Owner"}, "email": {"owner@example.test"}, "password": {"long-password"}, "password_confirmation": {"long-password"}}).AssertRedirect("/")
	c.Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "photo.png", 64, 64)).AssertRedirect("/settings")
	c.Get("/settings/avatar").AssertOK()
	c.Post("/logout", nil).AssertRedirect("/login")
	c.Post("/register", url.Values{"name": {"Other"}, "email": {"other@example.test"}, "password": {"long-password"}, "password_confirmation": {"long-password"}}).AssertRedirect("/")
	c.Get("/settings/avatar").AssertNotFound()
	c.Delete("/settings/avatar").AssertRedirect("/settings")
	c.Post("/logout", nil).AssertRedirect("/login")
	c.Post("/login", url.Values{"email": {"owner@example.test"}, "password": {"long-password"}}).AssertRedirect("/")
	c.Get("/settings/avatar").AssertOK()
}

func TestAvatarUploadsRejectInvalidFilesAndRequireAuthentication(t *testing.T) {
	c := tests.New(t)
	c.Get("/settings/avatar").AssertRedirect("/login")
	c.Post("/settings/avatar", nil).AssertRedirect("/login")
	c.Delete("/settings/avatar").AssertRedirect("/login")
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	c.Post("/settings/avatar", nil).AssertInvalid("avatar")
	for _, file := range []webtest.File{
		{Field: "avatar", Name: "renamed.png", Content: []byte("not an image")},
		{Field: "avatar", Name: "image.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`)},
	} {
		c.Upload("/settings/avatar", nil, file).AssertInvalid("avatar")
	}
	c.Get("/settings/avatar").AssertNotFound()
}
