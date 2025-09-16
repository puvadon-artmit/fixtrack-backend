package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesUser(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	UserRepository := repositories.NewUserRepositoryDB(db)
	UserService := services.NewUserService(UserRepository)
	UserHandler := handlers.NewUserHandler(UserService)

	app.Post("/create-user", UserHandler.CreateUserHandler)
	app.Post("/sign-in", UserHandler.LoginDBHandler)
	app.Post("/sign-out", UserHandler.LogoutDBHandler)
	app.Get("/get-by-profile/", UserHandler.GetProfileCookie)
	app.Get("/get-by-id/:user_id", UserHandler.GetUserByIDHandler)
	app.Get("/get-all-user", UserHandler.GetAllUserHandler)
	app.Patch("/update-user/:user_id", UserHandler.UpdateUserHandler)

	app.Post("/sign-in-jwt", UserHandler.LoginHandler)
	app.Get("/get-by-profile-jwt", UserHandler.GetProfileHandler)

	return app
}
