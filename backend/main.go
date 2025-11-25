package main

import (
	"log"
	"net/http"

	_ "monolith/docs" // swagger docs
	"monolith/orders"
	"monolith/products"
	"monolith/users"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Monolith API
// @version 1.0
// @description Учебный монолит с Users, Products и Orders
// @host localhost:8080
// @BasePath /
func main() {
	mux := http.NewServeMux()

	// Users
	mux.HandleFunc("/users", users.HandleUsers)
	mux.HandleFunc("/users/", users.HandleUserByID)

	// Products
	mux.HandleFunc("/products", products.HandleProducts)
	mux.HandleFunc("/products/", products.HandleProductByID)

	// Orders
	mux.HandleFunc("/orders", orders.HandleOrders)
	mux.HandleFunc("/orders/", orders.HandleOrderByID)

	// Swagger
	mux.Handle("/swagger/", httpSwagger.WrapHandler)

	log.Println("🚀 Server running at http://localhost:8080")
	log.Println("📘 Swagger UI: http://localhost:8080/swagger/index.html")

	http.ListenAndServe(":8080", mux)
}
