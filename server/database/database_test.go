package database

import (
	"fmt"
	"os"
	"testing"

	"github.com/joho/godotenv"
)


func TestConnectDB(t *testing.T) {
	// fmt.Println(os.Getenv("DB_USERNAME"))
	err := godotenv.Load("../.env")
	if err != nil {
		t.Fatal("Failed to load .env file")
	}
	username := os.Getenv("DB_USERNAME")
	password := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	fmt.Println(username, password, dbName, host, port)

}