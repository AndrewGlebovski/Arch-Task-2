package contracts

import "time"

type CheckResult struct {
	Check   string `json:"check"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type Report struct {
	SubmissionID string        `json:"submission_id"`
	AssignmentID string        `json:"assignment_id"`
	Student      string        `json:"student"`
	FileID       string        `json:"file_id"`
	Filename     string        `json:"filename"`
	Status       string        `json:"status"`
	Success      bool          `json:"success"`
	Details      []CheckResult `json:"details"`
	CreatedAt    time.Time     `json:"created_at"`
}

type AssignmentReports struct {
	AssignmentID string   `json:"assignment_id"`
	Total        int      `json:"total"`
	Reports      []Report `json:"reports"`
}

const (
	StatusOK      = "ok"
	StatusWarning = "warning"
	StatusFailed  = "failed"
)
