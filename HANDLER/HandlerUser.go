package handler

import (
	model "GC3/Model"
	service "GC3/SERVICE"
	"net/http"

	"github.com/labstack/echo/v4"
)

type handler struct {
	service     service.MysqlServ
	mailer      service.Mailer
	authService *service.AuthService
}

func NewUserHandler(service service.MysqlServ) handler {
	return handler{
		service: service,
	}
}

// Register godoc
// @Summary      Register a new user
// @Description  Create a new user account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        user  body      model.Users  true  "User Registration Data"
// @Success      201   {object}  model.Users
// @Failure      400   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /Register [post]
func (h *handler) Register(c echo.Context) error {
	var user model.Users
	if err := c.Bind(&user); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}

	err := h.service.Register(user)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, user)
}

// Login godoc
// @Summary      User Login
// @Description  Authenticate user and return a JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        credentials  body      model.Users  true  "Login Credentials (Email & Password)"
// @Success      200          {string}  string       "JWT Token"
// @Failure      400          {object}  model.ErrorResponse
// @Router       /Login [post]
func (h *handler) Login(c echo.Context) error {
	var user model.Users
	err := c.Bind(&user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}
	token, err := h.service.Login(user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}
	tokengen, err := h.authService.GenerateToken(token.User_id, token.Email)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}
	return c.JSON(http.StatusOK, tokengen)
}

// UpdateDeposit godoc
// @Summary      Verify user token
// @Description  Update the balance/deposit for a user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      model.Users  true  "Verified"
// @Success      200   {object}  model.Users
// @Failure      400   {object}  model.ErrorResponse
// @Router       /Verify [get]
func (h *handler) Verify(c echo.Context) error {
	token := c.QueryParam("token")
	if err := h.service.VerifyEmail(token); err != nil {
		return c.HTML(400, "Invalid or expired token")
	}
	return c.HTML(200, "<h1>Email verified! You can now login.</h1>")
}

// UpdateDeposit godoc
// @Summary      Update user deposit
// @Description  Update the balance/deposit for a user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      model.Users  true  "Updated User Data"
// @Success      200   {object}  model.Users
// @Failure      400   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /Update-deposit [put]
func (h *handler) UpdateDeposit(c echo.Context) error {
	token, err := h.authService.ParseToken(c)
	var user model.Users
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}
	err = c.Bind(&user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}
	err = h.service.UpdateUser(token.Email, user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, user)
}

// UpdatePassSendemail godoc
// @Summary      Send email verification
// @Description  Update the password
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      model.Users  true  "Sent email"
// @Success      200   {object}  model.Users
// @Failure      400   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /UpdatePassSendEmail [post]
func (h *handler) UpdatePassSendEmail(c echo.Context) error {
	token, err := h.authService.ParseToken(c)
	var user model.Users
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}
	err = c.Bind(&user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}
	err = h.service.UpdatePassSendEmail(token.Email, user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, user)
}

// UpdatePass godoc
// @Summary      Update user pass
// @Description  Update the password
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        user  body      model.Users  true  "Updated User Data"
// @Success      200   {object}  model.Users
// @Failure      400   {object}  model.ErrorResponse
// @Router       /Update-pass [put]
func (h *handler) UpdatePass(c echo.Context) error {
	email := c.QueryParam("email")
	var user model.Users
	err := c.Bind(&user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}
	err = h.service.UpdatePass(email, user)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusOK, user)
}
