package appserver

import (
	"time"

	"github.com/prime399/clawdashboard/internal/apprefresh"
)

func parseLogTimestamp(raw string) (time.Time, string) {
	return apprefresh.ParseLogTimestamp(raw)
}
