package controller

import (
	// "time"

	"github.com/ajiistwn/go-fiber-blog/database"
	"github.com/ajiistwn/go-fiber-blog/model"
	"github.com/gofiber/fiber/v2"
)

func BlogIndex(c *fiber.Ctx) error {
	var blogs []model.Blog
	db := database.DBConn
	db.Find(&blogs)
	// time.Sleep(2 * time.Second) // Simulate delay
	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "Blog List",
		"data": blogs,
	})
}

func BlogShow(c *fiber.Ctx) error {

	id := c.Params("id")
	var blog model.Blog
	db := database.DBConn
	result := db.First(&blog, id)
	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"statusText": "Not Found",
			"message": "Blog not found",
		})
	}

	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "Blog Detail",
		"data": blog,
	})
}

func BlogStore(c *fiber.Ctx) error {

    blog := new(model.Blog)

    if err := c.BodyParser(&blog); err != nil { // ← bukan &blog
        return c.Status(400).JSON(fiber.Map{
            "statusText": "Bad Request",
            "message": "Cannot parse JSON",
            "error": err.Error(),
        })
    }

    result := database.DBConn.Create(&blog) // ← bukan &blog

    if result.Error != nil {
        return c.Status(500).JSON(fiber.Map{
            "statusText": "Internal Server Error",
            "message": "Could not create blog",
            "error": result.Error.Error(),
        })
    }

    return c.JSON(fiber.Map{
        "statusText": "OK",
        "message": "Blog Created",
        "data": blog,
    })
}


func BlogUpdate(c *fiber.Ctx) error {
	id := c.Params("id")
	var blog model.Blog
	db := database.DBConn
	
	result := db.First(&blog, id)
	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"statusText": "Not Found",
			"message": "Blog not found",
		})
	}
	
	if err := c.BodyParser(&blog); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"statusText": "Bad Request",
			"message": "Cannot parse JSON",
			"error": err.Error(),
		})
	}
	
	db.Save(&blog)

	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "Blog Updated",
		"data": blog,
	})
}

func BlogDelete(c *fiber.Ctx) error {
	id := c.Params("id")
	var blog model.Blog
	db := database.DBConn
	
	result := db.First(&blog, id)
	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"statusText": "Not Found",
			"message": "Blog not found",
		})
	}
	
	db.Delete(&blog)

	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "Blog Deleted",
	})
}