package period

import "time"

func GetCurrentPKUP() (time.Time, time.Time) {
	now := time.Now().UTC()
	until := time.Date(now.Year(), now.Month(), 18, 23, 59, 59, 0, time.UTC)
	since := until.AddDate(0, -1, 1)
	since = time.Date(since.Year(), since.Month(), 19, 0, 0, 0, 0, time.UTC)
	return since, until
}
