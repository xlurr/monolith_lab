package products

type Product struct {
	ID    int     `json:"id" example:"1"`
	Name  string  `json:"name" validate:"required" example:"Laptop"`
	Price float64 `json:"price" validate:"required,gt=0" example:"999.99"`
}
