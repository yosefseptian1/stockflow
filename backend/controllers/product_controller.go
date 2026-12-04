package controllers

import (
	"net/http"
	"strconv"

	"stockflow/backend/dto"
	"stockflow/backend/models"
	"stockflow/backend/services"

	"github.com/labstack/echo/v4"
)

type ProductController struct {
	productService *services.ProductService
}

func NewProductController(productService *services.ProductService) *ProductController {
	return &ProductController{
		productService: productService,
	}
}

func (c *ProductController) ListProducts(ec echo.Context) error {
	search := ec.QueryParam("search")
	page, _ := strconv.Atoi(ec.QueryParam("page"))
	limit, _ := strconv.Atoi(ec.QueryParam("limit"))

	code, msg, data := c.productService.ListProducts(ec.Request().Context(), search, page, limit)

	return ec.JSON(code, models.ResponseResultModel{
		ResponseCode: code,
		Message:      msg,
		Data:         data,
	})
}

func (c *ProductController) ListMovementProducts(ec echo.Context) error {
	id, err := strconv.Atoi(ec.Param("id"))
	if err != nil || id <= 0 {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid product ID",
			Data:         nil,
		})
	}

	code, msg, data := c.productService.ListMovementProducts(ec.Request().Context(), id)

	return ec.JSON(code, models.ResponseResultModel{
		ResponseCode: code,
		Message:      msg,
		Data:         data,
	})
}

func (c *ProductController) CreateProduct(ec echo.Context) error {
	var req dto.CreateProductRequest
	if err := ec.Bind(&req); err != nil {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid JSON request body",
			Data:         nil,
		})
	}

	code, msg, data := c.productService.CreateProduct(ec.Request().Context(), &req)

	return ec.JSON(code, models.ResponseResultModel{
		ResponseCode: code,
		Message:      msg,
		Data:         data,
	})
}

func (c *ProductController) InsertStockProduct(ec echo.Context) error {
	id, err := strconv.Atoi(ec.Param("id"))
	if err != nil || id <= 0 {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid product ID",
			Data:         nil,
		})
	}

	var req dto.InsertStockRequest
	if err := ec.Bind(&req); err != nil {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid JSON request body",
			Data:         nil,
		})
	}

	code, msg, data, errorMsg := c.productService.InsertStockProduct(ec.Request().Context(), id, &req)

	if code != 200 {
		return ec.JSON(code, models.ResponseResultModel{
			ResponseCode: code,
			Message:      msg,
			Data:         data,
			Error:        errorMsg,
		})
	}

	return ec.JSON(code, models.ResponseResultModel{
		ResponseCode: code,
		Message:      msg,
		Data:         data,
	})
}

func (c *ProductController) UpdateProduct(ec echo.Context) error {
	id, err := strconv.Atoi(ec.Param("id"))
	if err != nil || id <= 0 {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid product ID",
			Data:         nil,
		})
	}

	var req dto.UpdateProductRequest
	if err := ec.Bind(&req); err != nil {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid JSON request body",
			Data:         nil,
		})
	}

	code, msg, data := c.productService.UpdateProduct(ec.Request().Context(), id, &req)

	return ec.JSON(code, models.ResponseResultModel{
		ResponseCode: code,
		Message:      msg,
		Data:         data,
	})
}

func (c *ProductController) DeleteProduct(ec echo.Context) error {
	id, err := strconv.Atoi(ec.Param("id"))
	if err != nil || id <= 0 {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid product ID",
			Data:         nil,
		})
	}

	code, msg, _, errorMsg := c.productService.DeleteProduct(ec.Request().Context(), id)

	if code == http.StatusNoContent {
		return ec.NoContent(http.StatusNoContent)
	}

	if errorMsg != nil {
		return ec.JSON(code, models.ResponseResultModel{
			ResponseCode: code,
			Message:      msg,
			Data:         nil,
			Error:        errorMsg,
		})
	}

	return ec.JSON(code, models.ResponseResultModel{
		ResponseCode: code,
		Message:      msg,
		Data:         nil,
	})
}
