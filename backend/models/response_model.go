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
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code string `json:"code,omitempty"`
}
