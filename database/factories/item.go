package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Item = factory.New(func(fake *factory.Faker) models.Item {
	return models.Item{Title: "A useful article", URL: new("https://example.com/article"), Type: "link"}
})
