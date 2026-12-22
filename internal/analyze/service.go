package analyze

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"glebovski/fizbuild/internal/clients"
	"glebovski/fizbuild/internal/shared"
)

type Service struct {
	repo  Repository
	store *clients.StoreClient
}

func NewService(repo Repository, store *clients.StoreClient) *Service {
	return &Service{repo: repo, store: store}
}

func (s *Service) Analyze(ctx context.Context, submissionID string) (Report, error) {
	if submissionID == "" {
		return Report{}, shared.NewAppError("invalid_input", "submission_id is required", 400)
	}

	sub, err := s.store.GetSubmission(ctx, submissionID)
	if err != nil {
		return Report{}, err
	}

	rc, err := s.store.DownloadFile(ctx, sub.FileID)
	if err != nil {
		return Report{}, err
	}
	defer rc.Close()

	data, err := io.ReadAll(io.LimitReader(rc, maxFileBytes+1))
	if err != nil {
		return Report{}, fmt.Errorf("read file from store: %w", err)
	}
	if int64(len(data)) > maxFileBytes {
		return Report{}, shared.NewAppError("file_too_large",
			fmt.Sprintf("file exceeds max size %d bytes", maxFileBytes), http.StatusRequestEntityTooLarge)
	}

	summary := analyze(sub.Filename, data)
	rep := Report{
		SubmissionID: sub.SubmissionID,
		AssignmentID: sub.AssignmentID,
		Student:      sub.Student,
		FileID:       sub.FileID,
		Filename:     sub.Filename,
		Status:       summary.Status,
		Success:      summary.Success,
		Details:      summary.Details,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.repo.Upsert(rep); err != nil {
		return Report{}, fmt.Errorf("upsert report: %w", err)
	}

	return rep, nil
}

func (s *Service) GetReport(submissionID string) (Report, error) {
	rep, ok := s.repo.ByID(submissionID)
	if !ok {
		return Report{}, shared.NewAppError("not_found", "report not found", 404)
	}
	return rep, nil
}

func (s *Service) ListByAssignment(assignmentID string) []Report {
	return s.repo.ByAssignment(assignmentID)
}
