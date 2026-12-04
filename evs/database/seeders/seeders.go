package seeders

import (
	"app/database/factories"
	"context"

	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	_, err := factories.Product.CreateMany(ctx, 50)
	return err
}
