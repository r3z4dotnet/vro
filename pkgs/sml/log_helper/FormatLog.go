package log_helper

import (
	"strconv"
	"time"
)

func FormatLog(logType string, logText string) string {
	var logTypePrefix string

	switch logType {
	case "log":
		logTypePrefix = "[LOG..]"
	case "error":
		logTypePrefix = "[ERROR]"
	case "fatal":
		logTypePrefix = "[FATAL]"
	}

	timeStamp := strconv.FormatInt(time.Now().UnixNano(), 10)
	timeStampPrefix := "[TIME:" + timeStamp + "] "

	return logTypePrefix + timeStampPrefix + logText
}
