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

	http.ListenAndServe(":3000", app)
}
