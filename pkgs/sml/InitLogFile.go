// A simple logging tool
// By: @Rez
//
// Its full form could be: Simple Management of Logs, Save My Logs, SMall Logger or really anything you want!
package sml

import "github.com/google/uuid"

// Initializing a logfile,
// takes inpit
func InitLogFile(logsFolderPath string, logFileName string) {
	if logFileName == "" {
		logFileName = string(uuid.NewV7(), 10) + ".log"
	}
}