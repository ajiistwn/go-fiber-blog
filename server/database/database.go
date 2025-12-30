package database

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DBConn *gorm.DB

func ConnectDB() {
    // Load .env
    if err := godotenv.Load(); err != nil {
        fmt.Println("Warning: .env file not found")
    }

    user := os.Getenv("DB_USERNAME")
    password := os.Getenv("DB_PASSWORD")
    dbName := os.Getenv("DB_NAME")
    host := os.Getenv("DB_HOST")
    port := os.Getenv("DB_PORT")

    // fmt.Println("ENV:", user, password, dbName, host, port) // debug

    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        user, password, host, port, dbName)

    database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
        Logger: logger.Default.LogMode(logger.Error),
    })
    if err != nil {
        panic("Failed to connect to database! error: " + err.Error())
    }

    fmt.Println("Database connection established")
    // database.AutoMigrate(new(model.Blog), new(model.User))

    DBConn = database
}
