package port

import (
	"context"
	d "gohex101/internal/core/domain"
)

type CoffeesRepository interface {
	GetAllCoffees(ctx context.Context) ([]*d.Coffee, error)
	CreateCoffee(ctx context.Context, coffee *d.Coffee) (*d.Coffee, error)
	GetCoffeeByID(ctx context.Context, id string) (*d.Coffee, error)
	UpdateCoffeeByID(ctx context.Context, id string, coffee *d.Coffee) (*d.Coffee, error)
}
type CoffeesService interface {
	GetAllCoffees(ctx context.Context) ([]*d.Coffee, error)
	CreateCoffee(ctx context.Context, coffee *d.Coffee) (*d.Coffee, error)
	GetCoffeeByID(ctx context.Context, id string) (*d.Coffee, error)
	UpdateCoffeeByID(ctx context.Context, id string, coffee *d.Coffee) (*d.Coffee, error)
}
