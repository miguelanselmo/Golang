package main

import (
	"fmt"
	"time"
)

const (
	logInfo    = "INFO"
	logWarning = "WARNING"
	logError   = "ERROR"
)

type logEntry struct {
	time     time.Time
	severity string
	message  string
}

var logCh = make(chan logEntry, 50)
var doneCh = make(chan struct{})

func logger() {
	for {
		select {
		case entry := <-logCh:
			fmt.Printf("%v - [%v]%v\n", entry.time.Format(time.RFC3339), entry.severity, entry.message)
		case <-doneCh:
			break
		}
	}
}

func main() {
	go logger()
	logCh <- logEntry{time.Now(), logInfo, "App is staring"}
	logCh <- logEntry{time.Now(), logInfo, "App is shutting down"}
	time.Sleep(time.Second)
	doneCh <- struct{}{}
}
