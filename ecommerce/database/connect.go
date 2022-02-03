package database

import (
	"database/sql"
	"ecommerce/logger"
	"ecommerce/structure"
	"encoding/json"
	"io/ioutil"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB = conn()
var log = logger.Logger

func conn() (db *sql.DB) {
	config := getConfig()
	db, err := sql.Open(config.Driver, config.User+":"+config.Password+"@/"+config.Database+"?parseTime=true")

	if err != nil {
		log.Println(err)
	}

	db.SetMaxIdleConns(2)
	db.SetMaxOpenConns(2)

	return db
}

func getConfig() structure.DBConfig {
	var config structure.DBConfig
	data, err := os.Open("src/config/db.json")
	if err != nil {
		log.Println(err)
	}
	defer data.Close()

	byteValue, err := ioutil.ReadAll(data)
	if err != nil {
		log.Println(err)
	}

	err = json.Unmarshal(byteValue, &config)

	if err != nil {
		log.Println(err)
	}

	return config
}
