package dto

type SalesOrderInsert struct {
	Customer string           `json:"customer"`
	Items    []SalesOrderItem `json:"items"`
}

type SalesOrderItem struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}
