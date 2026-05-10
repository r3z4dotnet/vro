package log_helper

import (
	"time"
)

var currentFileID = time.Now().UnixMilli()

func DispatchLog(logType string, logText string) {
	formatedLog := FormatLog(logType, logText)
	fileID := currentFileID

	WriteToLogFile(formatedLog, fileID)
}
