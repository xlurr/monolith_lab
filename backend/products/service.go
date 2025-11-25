package products

import "errors"

var products = []Product{
	{ID: 1, Name: "Laptop", Price: 1200},
	{ID: 2, Name: "Mouse", Price: 25},
}
var lastID = 2

func GetAll() []Product { return products }

func GetByID(id int) (*Product, error) {
	for _, p := range products {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, errors.New("product not found")
}

func Create(p Product) (*Product, error) {
	lastID++
	p.ID = lastID
	products = append(products, p)
	return &p, nil
}
