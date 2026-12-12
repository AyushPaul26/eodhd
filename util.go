package eodhd

import "time"

// GetPtrString returns a pointer to the given string value.
func GetPtrString(v string) *string {
	return &v
}

// GetPtrTime returns a pointer to the given time.Time value.
func GetPtrTime(v time.Time) *time.Time {
	return &v
}
