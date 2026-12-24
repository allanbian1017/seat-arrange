// Package usecase holds what the site does: who may sign in, what happens to a chart, and how
// student turns run. It implements the use cases that package domain defines, one file for each.
// What it needs from outside, it gets through the interfaces in packages repo and service, and
// main.go hands it the real ones. So it knows neither the web nor Firestore.
//
// Every function is told the moment its request arrived, and never looks at the clock.
package usecase
