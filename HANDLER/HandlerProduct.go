package handler

import (
	model "GC3/Model"
	"net/http"

	"github.com/labstack/echo/v4"
)

// CreateProduct godoc
// @Summary      Create a new product
// @Description  Add a new product to the inventory
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        product  body      model.Product  true  "Product Data"
// @Success      201      {object}  model.Product
// @Failure      400      {object}  model.ErrorResponse
// @Failure      500      {object}  model.ErrorResponse
// @Router       /Products [post]
func (h *handler) CreateProduct(c echo.Context) error {
	var product model.Product
	if err := c.Bind(&product); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}

	err := h.service.CreateProduct(product)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, product)
}

// GetProduct godoc
// @Summary      Get all products
// @Description  Retrieve a list of all products in the store
// @Tags         products
// @Produce      json
// @Success      201      {array}   model.Product
// @Failure      500      {object}  model.ErrorResponse
// @Router       /Products [get]
func (h *handler) GetProduct(c echo.Context) error {
	data, err := h.service.GetProduct()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, data)
}

// GetProduct godoc
// @Summary      Update product
// @Description  Retrieve a list of all products in the store
// @Tags         products
// @Produce      json
// @Param        user  body      model.Users  true  "Update product"
// @Success      200   {object}  model.Users
// @Failure      400   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
func (h *handler) UpdateProduct(c echo.Context) error {
	var product model.Product
	if err := c.Bind(&product); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, model.ErrorResponse{Message: err.Error()})
	}
	err := h.service.UpdateProduct(product)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, model.ErrorResponse{Message: err.Error()})
	}

	return c.JSON(http.StatusCreated, "success")
}
