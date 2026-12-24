package domain

import "context"

// UptimeUsecase remembers when the server last worked, so students get back the time that a stop
// took from them (R66). A stop is a server that was off, or one that could not reach the database.
type UptimeUsecase interface {
	// Awake has to succeed before anyone gets an answer about turns. Normally it does nothing.
	Awake(ctx context.Context) error
	// Beat records that the server works now, after making up for a stop.
	Beat(ctx context.Context) error
	// WorkedUntil counts the server as working up to a later moment. TestClock says so before it
	// moves the time there.
	WorkedUntil(ctx context.Context, at int64) error
	// Settle moves turns on even when no page is open.
	Settle(ctx context.Context) error
}
