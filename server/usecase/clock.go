package usecase

import "time"

// clock is where a use case gets the time from. main.go hands every use case the same one.
type clock func() time.Time

// now is the time as it is stored and sent. A use case asks once, when it begins, and then keeps
// to that moment.
func (c clock) now() int64 { return c().Unix() }
