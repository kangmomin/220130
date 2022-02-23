package main

import (
	"ecommerce/router"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	app := mux.NewRouter()

	app.Use(router.SetHeader)

	app.HandleFunc("/products", router.GetProducts).Methods("GET")
	app.HandleFunc("/product/{id}", router.GetProduct).Methods("GET")

	app.HandleFunc("/product", router.GetProduct).Methods("POST")

	http.ListenAndServe(":80", app)
}
