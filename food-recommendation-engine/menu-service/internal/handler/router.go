package handler

import "github.com/gofiber/fiber/v3"

func SetupRoutes(app *fiber.App, menuHandler *MenuHandler) {
	api := app.Group("/api")
	v1 := api.Group("/v1")

	menuItems := v1.Group("/menu-items")
	menuItems.Post("/", menuHandler.CreateMenuItem)
	menuItems.Get("/", menuHandler.ListMenuItems)
	menuItems.Get("/:id", menuHandler.GetMenuItem)
	menuItems.Put("/:id", menuHandler.UpdateMenuItem)
	menuItems.Delete("/:id", menuHandler.DeleteMenuItem)
}
