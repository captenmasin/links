package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestRegistrationStaysSignedInOvernight(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database", "SESSION_LIFETIME": "120"}))
	c.Post("/register", url.Values{
		"name":                  {"Mason"},
		"email":                 {"test@example.com"},
		"password":              {"long-password"},
		"password_confirmation": {"long-password"},
	}).AssertRedirect("/").AssertCookiePresent("remember_web")

	c.Travel(24*time.Hour).Get("/").AssertOK().AssertInertia("Library").AssertProp("user.email", "test@example.com")
	c.Post("/logout", nil).AssertRedirect("/login").AssertCookieExpired("remember_web")
	c.Get("/").AssertRedirect("/login")
}

func TestLoginRespectsKeepMeSignedIn(t *testing.T) {
	for _, test := range []struct {
		name     string
		remember bool
	}{
		{"remembered", true},
		{"temporary", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			c := tests.New(t, laraveltest.Env(map[string]string{"SESSION_DRIVER": "database", "SESSION_LIFETIME": "120"}))
			user := c.Create(factories.User)
			form := url.Values{"email": {user.Email}, "password": {"password"}}
			if test.remember {
				form.Set("remember", "1")
			}
			c.Post("/login", form).AssertRedirect("/")

			c.Travel(24 * time.Hour)
			if !test.remember {
				c.Get("/").AssertRedirect("/login")
				return
			}
			c.Get("/").AssertOK().AssertInertia("Library").AssertProp("user.id", user.ID)
			c.Post("/logout", nil).AssertRedirect("/login").AssertCookieExpired("remember_web")
			c.Get("/").AssertRedirect("/login")
		})
	}
}
