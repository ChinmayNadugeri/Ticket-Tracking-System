package logger

import (
	"log"
	"os"
)

var Log *log.Logger

func Init() {

	file, _ := os.OpenFile(
		"app.log",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0666,
	)

	Log = log.New(file, "", log.Ldate|log.Ltime|log.Lshortfile)
}