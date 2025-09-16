package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesCustomer(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	CustomerRepository := repositories.NewCustomerRepositoryDB(db)
	CustomerService := services.NewCustomerService(CustomerRepository)
	CustomerHandler := handlers.NewCustomerHandler(CustomerService)

	app.Post("/create-customer", CustomerHandler.CreateCustomerHandler)
	app.Post("/sign-in", CustomerHandler.LoginHandler)
	app.Get("/get-by-profile", CustomerHandler.GetProfileHandler)
	app.Get("/get-by-id/:customer_id", CustomerHandler.GetCustomerByIDHandler)
	app.Get("/get-all-customer", CustomerHandler.GetAllCustomerHandler)
	app.Patch("/update-customer/:customer_id", CustomerHandler.UpdateCustomerHandler)

	return app
}
