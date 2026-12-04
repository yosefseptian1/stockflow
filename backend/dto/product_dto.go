package dto

type CreateProductRequest struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price *int   `json:"price"`
}

type UpdateProductRequest struct {
	SKU   string `json:"sku"`
	Name  string `json:"name"`
	Price *int   `json:"price"`
}

type InsertStockRequest struct {
	Type string  `json:"type"`
	Qty  int     `json:"qty"`
	Note *string `json:"note"`
}
