package util

import (
	"fmt"
	"os"
	"time"

	// wrcsalesordero3 "git.worten.net/digital/backend/wrcintegrationlayer/internal/domain/wrcsalesordero3"

	JSONlog "go.worten.net/digital/packages/json-log"
)

var (
	env = os.Getenv("ENV")
)

func FormatDate(now time.Time) string {
	return fmt.Sprintf("TO_DATE('%s', 'YYYY-MM-DD')", now.UTC().Format("2006-01-02"))
}

func FormatDateTime(now time.Time) string {
	return fmt.Sprintf("TO_DATE('%s', 'YYYY-MM-DD HH24:MI:SS')", now.UTC().Format("2006-01-02T15:04:05"))
}

func NewLog() (JSONlog.Logger, error) {
	logger := JSONlog.New(JSONlog.Conf{
		Writer: os.Stdout,
		Level:  level(),
	})
	return logger, nil
}

func level() JSONlog.Level {

	switch env {
	case "prd":
		return JSONlog.ErrorLevel
	case "local":
		return JSONlog.DebugLevel
	case "dev":
		return JSONlog.InfoLevel
	case "pp":
		return JSONlog.ErrorLevel
	default:
		return JSONlog.InfoLevel
	}
}
