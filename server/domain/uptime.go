package domain

import "context"

// UptimeUsecase remembers when the server last worked, so students get back the time that a stop
// took from them (R66). A stop is a server that was off, or one that could not reach the database.
type UptimeUsecase interface {
	// Awake has to succeed before anyone gets an answer about turns. Normally it does nothing.
	Awake(ctx context.Context, now int64) error
	// Beat records that the server works at this moment, after making up for a stop.
	Beat(ctx context.Context, now int64) error
	// Record is Beat for a server that is known not to have stopped.
	Record(ctx context.Context, now int64) error
	// Settle moves turns on even when no page is open.
	Settle(ctx context.Context, now int64) error
}
