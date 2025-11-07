package service

import (
	"context"
	d "gohex101/internal/core/domain"
	p "gohex101/internal/core/port"
)

type CoffeesService struct {
	CoffeeRepo p.CoffeesRepository
}

func NewCoffeesService(repo p.CoffeesRepository) *CoffeesService {
	return &CoffeesService{CoffeeRepo: repo}
}
func (s *CoffeesService) CreateCoffee(ctx context.Context, coffee *d.Coffee) (*d.Coffee, error) {
	newCoffee, err := s.CoffeeRepo.CreateCoffee(ctx, coffee)
	if err != nil {
		return nil, err
	}
	return newCoffee, nil
}

func (s *CoffeesService) GetAllCoffees(ctx context.Context) ([]*d.Coffee, error) {
	coffees, err := s.CoffeeRepo.GetAllCoffees(ctx)
	if err != nil {
		return nil, err
	}
	return coffees, nil
}
func (s *CoffeesService) GetCoffeeByID(ctx context.Context, id string) (*d.Coffee, error) {
	coffee, err := s.CoffeeRepo.GetCoffeeByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return coffee, nil
}

func (s *CoffeesService) UpdateCoffeeByID(ctx context.Context, id string, coffee *d.Coffee) (*d.Coffee, error) {
	coffees, err := s.CoffeeRepo.UpdateCoffeeByID(ctx, id, coffee)
	if err != nil {
		return nil, err
	}
	return coffees, nil
}
