package router

import (
	"ecommerce/database"
	"ecommerce/logger"
	"ecommerce/structure"
	"encoding/json"
	"fmt"
	"net/http"
)

var db = database.DB
var log = logger.Logger

type resJson struct {
	Message string               `json:"message"`
	Error   bool                 `json:"error"`
	Data    []structure.Products `json:"data"`
}

func GetProducts(res http.ResponseWriter, req *http.Request) {
	var resJson resJson
	query := "SELECT * FROM product"

	rows, err := db.Query(query)
	if err != nil {
		log.Println(err)
		resJson.Error = true
		resJson.Message = "Database Error"
		productsJson, _ := json.Marshal(resJson)
		res.WriteHeader(500)
		fmt.Fprint(res, string(productsJson))
		return
	}

	var products []structure.Products

	for rows.Next() {
		var row structure.Products
		err := rows.Scan(&row.Id, &row.Name, &row.Price, &row.Vendor, &row.Image,
			&row.Category, &row.Star, &row.VendorItem, &row.Created, &row.SellerId)
		if err != nil {
			log.Println(err)
			resJson.Error = true
			resJson.Message = "Not Found"
			productsJson, _ := json.Marshal(resJson)
			res.WriteHeader(404)
			fmt.Fprint(res, string(productsJson))
			return
		}
		products = append(products, row)
	}

	resJson.Data = products
	resJson.Message = "success"
	productsJson, _ := json.Marshal(resJson)
	res.WriteHeader(200)
	fmt.Fprint(res, string(productsJson))
}

func addProduct(res http.ResponseWriter, req *http.Request) {
	var body structure.Products
	var resJson resJson

	err := json.NewDecoder(req.Body).Decode(&body)
	if err != nil {
		log.Println(err)
		resJson.Error = true
		resJson.Message = "Not Found"
		productsJson, _ := json.Marshal(resJson)
		res.WriteHeader(404)
		fmt.Fprint(res, string(productsJson))
		return
	}

	// body.
}
