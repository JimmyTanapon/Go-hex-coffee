package handler

import (
	"fmt"
	"gohex101/internal/core/domain"
	"gohex101/internal/core/port"

	"github.com/gofiber/fiber/v2"
)

type CoffeesHandler struct {
	// Add necessary fields here
	coffeeService port.CoffeesService
}

func NewCoffeesHandler(coffeeService port.CoffeesService) *CoffeesHandler {

	return &CoffeesHandler{
		coffeeService: coffeeService,
	}
}

func (h *CoffeesHandler) GetAllCoffees(c *fiber.Ctx) error {
	coffees, err := h.coffeeService.GetAllCoffees(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(coffees)
}

// // You can add more handler methods here, e.g., CreateCoffee, GetCoffeeByID, etc.
func (h *CoffeesHandler) CreateCoffee(c *fiber.Ctx) error {
	coffee := new(domain.Coffee)

	if err := c.BodyParser(coffee); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}
	fmt.Println("Received coffee:", coffee)

	newCoffee, err := h.coffeeService.CreateCoffee(c.Context(), coffee)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Status(fiber.StatusCreated).JSON(newCoffee)

	return nil
}

func (h *CoffeesHandler) GetCoffeeByID(c *fiber.Ctx) error {
	id := c.Params("id")
	fmt.Println("Fetching coffee with ID:", id)
	coffee, err := h.coffeeService.GetCoffeeByID(c.Context(), id)

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(coffee)
}
func (h *CoffeesHandler) UpdateCoffeeByID(c *fiber.Ctx) error {
	id := c.Params("id")
	coffee := new(domain.Coffee)

	if err := c.BodyParser(coffee); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}
	updateCoffee, err := h.coffeeService.UpdateCoffeeByID(c.Context(), id, coffee)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(updateCoffee)

}
