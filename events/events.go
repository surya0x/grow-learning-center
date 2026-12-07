// Package events holds the domain events for Grow Learning Center.
package events

// ExamSubmitted fires when a student submits a CBT session.
type ExamSubmitted struct {
	SessionPublicID string
	UserID          int64
	PackageID       int64
	Score           int
	Total           int
}

// StudentCheckedIn fires when a student checks in to a class.
type StudentCheckedIn struct {
	UserID  int64
	ClassID int64
}
