// Package usecase holds what the site does: who may sign in, and what happens to a chart. It
// implements the use cases that package domain defines, one file for each. What it needs from
// outside, it gets through the interfaces in packages repo and service, and main.go hands it the
// real ones. So it knows neither the web nor Firestore.
//
// The time comes from outside too: each use case is made with a clock, which tests set by hand.
package usecase
