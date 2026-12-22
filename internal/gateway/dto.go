package gateway

import (
	"glebovski/fizbuild/internal/contracts"
	"time"
)

type AnalyzeInputDTO struct {
	SubmissionID string `json:"submission_id,omitempty"`
	AssignmentID string `json:"assignment_id"`
	Student      string `json:"student"`
	FileID       string `json:"file_id"`
	Filename     string `json:"filename"`
}

type SubmitResult struct {
	Submission contracts.Submission `json:"submission"`
	Report     contracts.Report     `json:"report"`
}

type SubmissionView struct {
	Submission contracts.Submission `json:"submission"`
	Report     *contracts.Report    `json:"report"`
	Warning    string               `json:"warning,omitempty"`
}

type AssignmentReportItem struct {
	SubmissionID string    `json:"submission_id"`
	Student      string    `json:"student"`
	Status       string    `json:"status"`
	Success      bool      `json:"success"`
	CreatedAt    time.Time `json:"created_at"`
}

type AssignmentReportsResponse struct {
	AssignmentID string                 `json:"assignment_id"`
	Total        int                    `json:"total"`
	SuccessCount int                    `json:"success_count"`
	FailedCount  int                    `json:"failed_count"`
	Submissions  []AssignmentReportItem `json:"submissions"`
}
