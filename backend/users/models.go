package users

type User struct {
	ID    int    `json:"id" example:"1"`
	Name  string `json:"name" validate:"required,min=2" example:"John Doe"`
	Email string `json:"email" validate:"required,email" example:"john@example.com"`
}
