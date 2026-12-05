package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/webtest"
)

func TestLibraryUploadSizeLimit(t *testing.T) {
	c := tests.New(t, laraveltest.FakeDisk("local"))
	queuetest.New(c)
	user := c.Create(factories.User)
	c = c.ActingAs(&user)
	content := make([]byte, 150*1024*1024+1)
	c.Upload("/items", nil, webtest.File{Field: "files[]", Name: "large.txt", Content: content[:len(content)-1]}).AssertRedirect("/")
	c.AssertDatabaseCount("items", 1)
	c.Upload("/items", nil, webtest.File{Field: "files[]", Name: "oversize.txt", Content: content}).AssertInvalid("files.0")
	c.AssertDatabaseCount("items", 1)
}
