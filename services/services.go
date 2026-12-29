package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Tables *Tables
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Tables: NewTables()}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
