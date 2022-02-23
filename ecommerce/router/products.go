package router

import (
	"ecommerce/database"
	"ecommerce/logger"
	"ecommerce/structure"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

var db = database.DB
var log = logger.Logger

type resJson struct {
	Message string               `json:"message"`
	Error   bool                 `json:"error"`
	Data    []structure.Products `json:"data"`
}

type resJsonId struct {
	Message string `json:"message"`
	Error   bool   `json:"error"`
	Data    int64  `json:"rowId"`
}

//error 처리
func errProcess(res http.ResponseWriter, resJson *resJson, message string, code int, err error) {
	log.Println(err)
	resJson.Error = true
	resJson.Message = message
	data, _ := json.Marshal(resJson)
	res.WriteHeader(code)
	fmt.Fprint(res, string(data))
}

//여러개의 제품 row를 가져옴
func GetProducts(res http.ResponseWriter, req *http.Request) {
	var resJson resJson
	query := "SELECT * FROM product"
	stmt, err := db.Prepare(query)
	if err != nil {
		errProcess(res, &resJson, "prepare query error", 400, err)
		return
	}

	rows, err := stmt.Query(query)
	if err != nil {
		errProcess(res, &resJson, "query error", 400, err)
		return
	}

	var products []structure.Products

	for rows.Next() {
		var row structure.Products
		err := rows.Scan(&row.Id, &row.Name, &row.Price, &row.Vendor, &row.Image,
			&row.Category, &row.Star, &row.VendorItem, &row.Created, &row.SellerId)
		if err != nil {
			errProcess(res, &resJson, "Not Found", 404, err)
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

func GetProduct(res http.ResponseWriter, req *http.Request) {
	var resJson resJson
	productId := mux.Vars(req)["id"]
	query := "SELECT * FROM product WHERE id=?"
	stmt, err := db.Prepare(query)
	if err != nil {
		errProcess(res, &resJson, "prepare query error", 400, err)
		return
	}

	err = stmt.QueryRow(query, productId).Scan(
		&resJson.Data[0].Id, &resJson.Data[0].SellerId, &resJson.Data[0].Name,
		&resJson.Data[0].Price, &resJson.Data[0].Vendor, &resJson.Data[0].Image,
		&resJson.Data[0].Category, &resJson.Data[0].Star, &resJson.Data[0].VendorItem,
		&resJson.Data[0].Created)
	if err != nil {
		errProcess(res, &resJson, "query error", 400, err)
		return
	}

	result, _ := json.Marshal(resJson)
	res.WriteHeader(200)
	fmt.Fprint(res, string(result))
}

//상품 추가
func addProduct(res http.ResponseWriter, req *http.Request) {
	var body structure.Products
	var resJson resJson
	var resJsonId resJsonId

	err := json.NewDecoder(req.Body).Decode(&body)
	if err != nil {
		errProcess(res, &resJson, "", 400, err)
		return
	}

	query := "INSERT INTO product (sellerId, name, price, vendor, image, category, star, vendorItem) VALUE (?, ?, ?, ?, ?, ?, ?, ?)"
	stmt, err := db.Prepare(query)
	if err != nil {
		errProcess(res, &resJson, "prepare query error", 400, err)
		return
	}

	data, err := stmt.Exec(body)
	if err != nil {
		errProcess(res, &resJson, "can't insert", 400, err)
		return
	}

	resJsonId.Data, _ = data.RowsAffected()
	resJsonId.Message = "success"
	result, _ := json.Marshal(resJsonId)
	res.WriteHeader(http.StatusCreated)
	fmt.Fprint(res, string(result))
}

//user session(?)을 랜덤 바이트로 뽑아서 일정 시간동안만 저장해 놓을 것이기 떄문에
//user id를 통해 pk를 가져올 수 있는 함수를 만들어야 할듯 함
