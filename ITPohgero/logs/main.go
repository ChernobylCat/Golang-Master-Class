package logs

import (
	"github.com/sirupsen/logrus"
	"log"
	"os"
)

func InitLog() *logrus.Logger {
	logFile, err := os.OpenFile("report/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}

	logging := logrus.New()
	logging.Out = logFile
	logging.SetFormatter(&logrus.TextFormatter{})

	return logging
}
