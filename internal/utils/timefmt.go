package utils

// FormatTime returns the formatted string of the given time.
import "time"

func FormatTime(t time.Time) string {
	return t.Format(time.RFC3339)
}
