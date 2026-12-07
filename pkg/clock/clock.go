// Package clock provides injectable clock implementations for deterministic code.
package clock

import "time"

// Clock supplies the current time.
type Clock interface {
	Now() time.Time
}

// FixedClock always returns its configured Current time.
type FixedClock struct {
	Current time.Time
}

// Now returns the configured time without changing its location or value.
func (c FixedClock) Now() time.Time {
	return c.Current
}

// SystemClock returns the current system time in UTC.
type SystemClock struct{}

// Now returns the current time normalized to UTC.
func (SystemClock) Now() time.Time {
	return time.Now().UTC()
}
