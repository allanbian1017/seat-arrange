package domain

// TestClock lets tests move the server's time forward instead of waiting. See DEV_SIGN_IN in
// settings.go.
type TestClock interface {
	// Skip moves the clock to a later time, and tells what time it is.
	Skip(seconds int64) (now int64)
}
