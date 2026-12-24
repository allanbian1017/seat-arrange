// Package domain is where a new feature starts. It defines what the site is about, before anything
// does the work: the charts and teachers, what goes into each use case and what comes out, the
// ways it can be refused, and the interfaces between the layers. The other packages implement
// those interfaces or use them, and domain imports none of them. It knows no web and no database.
//
// Charts and teachers are also the documents in Firestore, which enforces none of this. See
// docs/student-seat-choice-plan.md, "Database schema". Every time is a UNIX timestamp in whole
// seconds. A nil pointer is stored as null.
package domain

// Lengths of time, in seconds.
const (
	Minute = 60
	Hour   = 60 * Minute
	Day    = 24 * Hour

	KeepDeleted = 30 * Day  // after that, whatever was deleted is erased
	SignedInFor = 12 * Hour // after that, a teacher signs in again
)
