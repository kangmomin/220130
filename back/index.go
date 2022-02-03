package main

import (
	"e-commerce/router"

	"github.com/gorilla/mux"
)

func main() {
	app := mux.NewRouter()

	app.Use(router.SetHeader)

	app.HandleFunc("/products", router.GetProducts).Methods("GET")
}
