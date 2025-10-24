package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

func InitRouteForSwagger(app *fiber.App) {
	app.Get("/swagger/*", swagger.HandlerDefault)
}
