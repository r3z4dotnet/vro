package log

import "tangled.org/sillyrez.tngl.sh/vrote/helpers/log_helper"

func Log(message string) {
	fileID := log_helper.CurrentFileID
	formatedLog := log_helper.FormatLog("log", message)

	log_helper.WriteToLogFile(formatedLog, fileID)
}
