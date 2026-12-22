package contracts

import "time"

type Submission struct {
	SubmissionID string    `json:"submission_id"`
	FileID       string    `json:"file_id"`
	Student      string    `json:"student"`
	AssignmentID string    `json:"assignment_id"`
	Filename     string    `json:"filename"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"created_at"`
}
