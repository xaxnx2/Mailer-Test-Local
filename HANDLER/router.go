package handler

import (
	service "GC3/SERVICE"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, service service.MysqlServ, authSvc *service.AuthService) {
	handler := &handler{service: service, authService: authSvc}
	e.POST("/Register", handler.Register)
	e.POST("/Login", handler.Login)
	e.GET("/verify", handler.Verify)
	e.PUT("/Update-pass", handler.UpdatePass)
	protected := e.Group("")
	protected.Use(authSvc.JWTMiddleware())
	protected.PUT("/Update-deposit", handler.UpdateDeposit)
	protected.POST("/UpdatePassSendEmail", handler.UpdatePassSendEmail)
	protected.POST("/Product", handler.CreateProduct)
	protected.PUT("/Product", handler.UpdateProduct)
	protected.GET("/Product", handler.GetProduct)
	protected.POST("/Rental-history", handler.CreateRentalHistory)
	protected.GET("/Rental-history", handler.GetRentalHistory)

}
