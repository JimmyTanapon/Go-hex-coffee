package handler

import (
	"gohex101/internal/adapter/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
)

type Router struct {
	// Add necessary fields here
	*fiber.App
}

type RouterParam struct {
	Config         *config.HTTP
	CoffeesHandler CoffeesHandler
}

func NewRouter(p RouterParam) (*Router, error) {
	app := fiber.New()
	app.Use(healthcheck.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:4200,https://your-frontend.app",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		ExposeHeaders:    "Content-Length",
		AllowCredentials: true, // ถ้าใช้คุกกี้/เซสชัน
	}))

	api := app.Group(p.Config.Prefix + "/api")
	v1 := api.Group("/v1")
	{
		coffees := v1.Group("/coffees")
		{
			coffees.Get("/", p.CoffeesHandler.GetAllCoffees)
			coffees.Get("/:id", p.CoffeesHandler.GetCoffeeByID)
			coffees.Post("/create", p.CoffeesHandler.CreateCoffee)
			coffees.Put("/update/:id", p.CoffeesHandler.UpdateCoffeeByID)
		}
	}
	return &Router{app}, nil

}

func (r *Router) Start(listenAddress string) error {
	return r.Listen(listenAddress)

}
