package period

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGetCurrentPKUP(t *testing.T) {
	t.Run("returns 19th of previous month until 18th of current month in UTC", func(t *testing.T) {
		since, until := GetCurrentPKUP()

		require.Equal(t, 19, since.Day())
		require.Equal(t, 0, since.Hour())
		require.Equal(t, 0, since.Minute())
		require.Equal(t, 0, since.Second())
		require.Equal(t, time.UTC, since.Location())

		require.Equal(t, 18, until.Day())
		require.Equal(t, 23, until.Hour())
		require.Equal(t, 59, until.Minute())
		require.Equal(t, 59, until.Second())
		require.Equal(t, time.UTC, until.Location())

		// since is exactly one month before until
		require.Equal(t, until.AddDate(0, -1, 1).Month(), since.Month())
		require.True(t, since.Before(until))
	})

	t.Run("boundaries stay 19->18 regardless of local timezone (regression for the 18->18 bug)", func(t *testing.T) {
		original := time.Local
		defer func() { time.Local = original }()

		// A positive-offset zone used to shift a local-midnight start date back to the 18th.
		for _, name := range []string{"Europe/Warsaw", "UTC", "America/Los_Angeles"} {
			loc, err := time.LoadLocation(name)
			require.NoError(t, err)
			time.Local = loc

			since, until := GetCurrentPKUP()
			require.Equalf(t, 19, since.Day(), "since day must be 19 in TZ %s", name)
			require.Equalf(t, 18, until.Day(), "until day must be 18 in TZ %s", name)
		}
	})
}
