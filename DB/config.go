package db

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() string {
	_ = godotenv.Load()
	user := os.Getenv("user")
	password := os.Getenv("password")
	host := os.Getenv("host")
	port := os.Getenv("port")
	dbname := os.Getenv("dbname")

	if user == "" || password == "" || host == "" || port == "" || dbname == "" {
		log.Fatal("One or more required environment variables are missing")
	}

	psqlInfo := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable&prepareThreshold=0",
		user,
		password,
		host,
		port,
		dbname,
	)

	log.Println("Connected to database successfully")
	return psqlInfo
}
