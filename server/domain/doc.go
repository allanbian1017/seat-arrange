// Package domain is where a new feature starts. It defines what the site is about, before anything
// does the work. Each file is about one topic, such as chart.go. It holds the data, the use case
// interface that says what can be done with it, and what goes in and comes out.
//
// Package usecase implements the interfaces, and package handler calls them. Every function is
// told the moment its request arrived, and never looks at the clock. This package knows no web and
// no database, and imports no other layer.
//
// Charts, rounds and teachers are also the documents in Firestore, which enforces none of this.
// See docs/student-seat-choice-plan.md, "Database schema". Every time is a UNIX timestamp in whole
// seconds. A nil pointer is stored as null.
package domain
