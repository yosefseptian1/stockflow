package models

type PaginatedResponse[T any] struct {
	Data  []T `json:"data"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

type ResponseResultModel struct {
	ResponseCode int         `json:"ResponseCode"`
	Message      string      `json:"message"`
	Data         interface{} `json:"data"`
	Error        interface{} `json:"error,omitempty"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code string `json:"code,omitempty"`
}

type ErrorDetailStock struct {
	Code      string `json:"code,omitempty"`
	Available int    `json:"available,omitempty"`
}

type ErrorDetailStockInsertOrder struct {
	Code      string `json:"code,omitempty"`
	Available int    `json:"available,omitempty"`
	SKU       string `json:"sku,omitempty"`
}
