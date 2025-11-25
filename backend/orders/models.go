package orders

type Order struct {
	ID        int `json:"id" example:"1"`
	UserID    int `json:"user_id" validate:"required" example:"1"`
	ProductID int `json:"product_id" validate:"required" example:"1"`
	Quantity  int `json:"quantity" validate:"required,gt=0" example:"2"`
}
