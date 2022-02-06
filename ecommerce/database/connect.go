package database

import (
	"database/sql"
	"ecommerce/logger"
	"ecommerce/structure"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB = conn()
var log = logger.Logger

func conn() (db *sql.DB) {
	config := getConfig()
	db, err := sql.Open(config.Driver, config.User+":"+config.Password+"@/"+config.Database+"?parseTime=true")

	if err != nil {
		log.Fatalln(err)
	}

	db.SetMaxIdleConns(2)
	db.SetMaxOpenConns(2)

	return db
}

func getConfig() structure.DBConfig {
	var config structure.DBConfig

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalln(err)
	}

	config.User = os.Getenv("USER")
	config.Database = os.Getenv("DATABASE")
	config.Driver = os.Getenv("DRIVER")
	config.Password = os.Getenv("PASSWORD")

	return config
}
