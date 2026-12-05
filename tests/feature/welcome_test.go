package feature_test

import (
	"app/database/factories"
	"app/tests"
	"testing"
)

func TestSignedInUserCanOpenSavedItems(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/").AssertOK().AssertInertia("Library").AssertProp("library.items", []any{})
}
