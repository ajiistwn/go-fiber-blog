package controller

import (
	"github.com/ajiistwn/go-fiber-blog/database"
	"github.com/ajiistwn/go-fiber-blog/model"
	"github.com/gofiber/fiber/v2"
)

func UserIndex(c *fiber.Ctx) error {
	var users []model.User
	db := database.DBConn
	db.Find(&users)
	// time.Sleep(2 * time.Second) // Simulate delay
	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "User List",
		"data": users,
	})
}

func UserShow(c *fiber.Ctx) error {

	id := c.Params("id")
	var user model.User
	db := database.DBConn
	result := db.First(&user, id)
	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"statusText": "Not Found",
			"message": "User not found",
		})
	}

	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "User Detail",
		"data": user,
	})
}

func UserStore(c *fiber.Ctx) error {

    user := new(model.User)

    if err := c.BodyParser(&user); err != nil { // ← bukan &blog
        return c.Status(400).JSON(fiber.Map{
            "statusText": "Bad Request",
            "message": "Cannot parse JSON",
            "error": err.Error(),
        })
    }

    result := database.DBConn.Create(&user) // ← bukan &blog

    if result.Error != nil {
        return c.Status(500).JSON(fiber.Map{
            "statusText": "Internal Server Error",
            "message": "Could not create user",
            "error": result.Error.Error(),
        })
    }

    return c.JSON(fiber.Map{
        "statusText": "OK",
        "message": "User Created",
        "data": user,
    })
}


func UserUpdate(c *fiber.Ctx) error {
	id := c.Params("id")
	var user model.User
	db := database.DBConn
	
	result := db.First(&user, id)
	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"statusText": "Not Found",
			"message": "User not found",
		})
	}
	
	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"statusText": "Bad Request",
			"message": "Cannot parse JSON",
			"error": err.Error(),
		})
	}
	
	db.Save(&user)

	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "User Updated",
		"data": user,
	})
}

func UserDelete(c *fiber.Ctx) error {
	id := c.Params("id")
	var user model.User
	db := database.DBConn
	
	result := db.First(&user, id)
	if result.Error != nil {
		return c.Status(404).JSON(fiber.Map{
			"statusText": "Not Found",
			"message": "User not found",
		})
	}
	
	db.Delete(&user)
	c.Status(200)
	return c.JSON(fiber.Map{
		"statusText": "OK",
		"message": "Blog Deleted",
	})
}