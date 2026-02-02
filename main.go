package main

import (
	db "GC3/DB"
	handler "GC3/HANDLER"
	repository "GC3/REPOSITORY"
	service "GC3/SERVICE"
	"log"
	"os"

	_ "GC3/docs"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// @title Product Rental API
// @version 1.0

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	mailService := service.NewMailtrapMailer("a168c3bfef05d6", "6b2ed842573666")

	db, err := gorm.Open(postgres.New(
		postgres.Config{
			DSN:                  db.ConnectDB(),
			PreferSimpleProtocol: true}),
		&gorm.Config{
			PrepareStmt: false,
		})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	repo := repository.NewUserRepo(db)
	svc := service.NewUserService(repo, mailService)
	authSvc := service.NewAuthService(os.Getenv("secret"), 60)
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	handler.RegisterRoutes(e, svc, authSvc)

	e.GET("/swagger/*", echoSwagger.WrapHandler)
	e.Logger.Fatal(e.Start(":8080"))
}
