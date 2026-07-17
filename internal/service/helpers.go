package service

import "time"

// now returns the current time. Can be overridden in tests.
var now = time.Now

// java_minutesToDuration converts minutes to a time.Duration.
func java_minutesToDuration(minutes int) time.Duration {
	return time.Duration(minutes) * time.Minute
}
