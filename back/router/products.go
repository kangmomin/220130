package router

import (
	"e-commerce/databse"
	"e-commerce/logger"
	"e-commerce/structure"
	"encoding/json"
	"fmt"
	"net/http"
)

var db = databse.DB
var log = logger.Logger

type resJson struct {
	Message string
	Data    []structure.Products
}

func GetProducts(res http.ResponseWriter, req *http.Request) {
	query := "SELECT * FROM products"

	rows, err := db.Query(query)
	if err != nil {
		log.Fatalln(err)
	}

	var products []structure.Products
	for rows.Next() {
		var row structure.Products
		rows.Scan(&row)
		products = append(products, row)
	}

	var resJson *resJson
	resJson.Data = products
	resJson.Message = "success"
	productsJson, _ := json.Marshal(resJson)
	res.WriteHeader(200)
	fmt.Fprint(res, productsJson)
}
