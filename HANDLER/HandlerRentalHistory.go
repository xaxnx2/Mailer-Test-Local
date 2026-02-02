package handler

import (
	model "GC3/Model"
	"net/http"

	"github.com/labstack/echo/v4"
)

// CreateRentalHistory godoc
// @Summary      Record a rental
// @Description  Create a new rental history entry
// @Tags         rentals
// @Accept       json
// @Produce      json
// @Param        history  body      model.RentalHistory  true  "Rental Data"
// @Success      201      {object}  model.RentalHistory
// @Failure      400      {object}  model.ErrorResponse
// @Failure      500      {object}  model.ErrorResponse
// @Router       /Rental-history [post]
func (h *handler) CreateRentalHistory(c echo.Context) error {
	var history model.RentalHistory
	if err := c.Bind(&history); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}

	err := h.service.CreateRentalHistory(history)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, history)
}

// GetRentalHistory godoc
// @Summary      Get user rental history
// @Description  Retrieve rental history for the logged-in user via JWT
// @Tags         rentals
// @Produce      json
// @Security     ApiKeyAuth
// @Success      201      {array}   model.RentalHistory
// @Failure      500      {object}  model.ErrorResponse
// @Router       /Rental-history [get]
func (h *handler) GetRentalHistory(c echo.Context) error {
	userJWT, err := h.authService.ParseToken(c)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}
	data, err := h.service.GetRentalHistory(userJWT.UserID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, data)
}
