package controllers

import (
	"net/http"
	"stockflow/backend/dto"
	"stockflow/backend/models"
	"stockflow/backend/services"
	"strconv"

	"github.com/labstack/echo/v4"
)

type OrderController struct {
	orderService *services.OrderService
}

func NewOrderController(orderService *services.OrderService) *OrderController {
	return &OrderController{
		orderService: orderService,
	}
}

func (c *OrderController) InsertSalesOrder(ec echo.Context) error {
	var req dto.SalesOrderInsert
	if err := ec.Bind(&req); err != nil {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid JSON request body",
			Data:         nil,
		})
	}

	code, msg, data, errorMsg := c.orderService.InsertOrderSales(ec.Request().Context(), &req)

	if code != 201 {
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

func (c *OrderController) CancelOrderSales(ec echo.Context) error {
	id, err := strconv.Atoi(ec.Param("id"))
	if err != nil || id <= 0 {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid product ID",
			Data:         nil,
		})
	}

	code, msg, data, errorMsg := c.orderService.CancelOrderSales(ec.Request().Context(), id)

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

func (c *OrderController) DetailSalesOrder(ec echo.Context) error {
	id, err := strconv.Atoi(ec.Param("id"))
	if err != nil || id <= 0 {
		return ec.JSON(http.StatusBadRequest, models.ResponseResultModel{
			ResponseCode: http.StatusBadRequest,
			Message:      "Invalid product ID",
			Data:         nil,
		})
	}

	code, msg, data := c.orderService.DetailSalesOrder(ec.Request().Context(), id)

	return ec.JSON(code, models.ResponseResultModel{
		ResponseCode: code,
		Message:      msg,
		Data:         data,
	})
}
