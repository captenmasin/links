package feature_test

import (
	"app/database/factories"
	"app/tests"
	"testing"
)

func TestSignedInUserCanOpenSavedItems(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.ActingAs(&user).Get("/").AssertOK().AssertSee("Saved items").AssertSee("No saved items yet.")
}
