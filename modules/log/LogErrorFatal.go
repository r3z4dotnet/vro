package log

import (
	"os"

	"tangled.org/sillyrez.tngl.sh/vrote/modules/log/log_helper"
)

func Log(logText string) {
	log_helper.DispatchLog("log", logText)
}

func Error(logText string) {
	log_helper.DispatchLog("log", logText)
}

func Fatal(logText string) {
	log_helper.DispatchLog("log", logText)
	os.Exit(1)
}
