package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/sub_api/api/handlers"
)

func InitRoutesForSubscriptions(app *fiber.App, h *handlers.SubscriptionHandler) {
	api := app.Group("/subscriptions")

	api.Get("/total", h.GetTotalPriceInPeriod)
	api.Post("/", h.CreateSubscription)
	api.Get("/:id", h.GetSubscription)
	api.Delete("/:id", h.DeleteSubscription)
	api.Put("/:id", h.UpdateSubscription)
	api.Get("/", h.GetAllSubscriptions)

}
