package logger

import (
	"log"
	"os"
	"sync"
)

type logger struct {
	fileName string
	*log.Logger
}

var once sync.Once
var Logger = getLogger()

func getLogger() *logger {
	var logger *logger
	once.Do(func() {
		logger = setLogger("./log/error.log")
	})
	return logger
}

func setLogger(filePath string) *logger {
	file, _ := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0777)

	log.SetOutput(file)
	return &logger{
		fileName: file.Name(),
		Logger:   log.New(file, "e-commerce", log.Lshortfile),
	}
}
