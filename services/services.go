package services

import (
	"app/linkmeta"
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct{ LinkMetadata *linkmeta.Fetcher }

func New(env *config.Env, app *laravel.App) Services {
	return Services{LinkMetadata: linkmeta.New()}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
