package main

import (
	"github.com/ajiistwn/go-fiber-blog/database"
	"github.com/ajiistwn/go-fiber-blog/router"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func init () {
	database.ConnectDB()
	err := godotenv.Load(".env")
	if err != nil {
		panic("Failed to load .env file")
	}
}

func main() {
	// fmt.Println(os.Getenv("DB_USERNAME"))
	sqlDB, err := database.DBConn.DB()
	if err != nil {
		panic(err)
	}

	defer sqlDB.Close()
	
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to My Aplication",
		})
	})

	app.Use(logger.New())

	router.SetupRouter(app)


	app.Listen(":8080")
}