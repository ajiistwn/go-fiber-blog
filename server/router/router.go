package router

import (
	"github.com/ajiistwn/go-fiber-blog/controller"
	"github.com/gofiber/fiber/v2"
)


func SetupRouter(app *fiber.App) {	
	v1 := app.Group("/api/v1")
	blog := v1.Group("/blogs")
	user := v1.Group("/users")
	
	blog.Get("/", controller.BlogIndex)
	blog.Get("/:id", controller.BlogShow)
	blog.Post("/", controller.BlogStore)
	blog.Put("/:id", controller.BlogUpdate)
	blog.Delete("/:id", controller.BlogDelete)

	user.Get("/", controller.UserIndex)
	user.Get("/:id", controller.UserShow)
	user.Post("/", controller.UserStore)
	user.Put("/:id", controller.UserUpdate)
	user.Delete("/:id", controller.UserDelete)
	
}