package log_helper

import (
	"log"
	"os"
	"strconv"
)

func WriteToLogFile(logText string, fileID int64) {
	filePath := ".vrote/logs/" + strconv.FormatInt(fileID, 10) + ".log"

	f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	_, err = f.WriteString(logText + "\n")
	if err != nil {
		log.Fatal(err)
	}
}
