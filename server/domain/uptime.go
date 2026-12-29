package domain

import "context"

// UptimeUsecase remembers when the server last worked, so students get back the time that a stop
// took from them (R66). A stop is a server that was off, or one that could not reach the database.
//
// For example, Ann chooses from 10:00 to 10:10 and Ben from 10:10 to 10:20. The server stops at
// 10:02 and is back at 10:09. Ann could not choose for 7 minutes, and would have 1 minute left. So
// she gets a full period from 10:09 to 10:19, and Ben has his from 10:19 to 10:29.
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
