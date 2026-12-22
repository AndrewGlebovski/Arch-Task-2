package store

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"glebovski/fizbuild/internal/shared"
)

type Service struct {
	repo  Repository
	files *FileStore
}

func NewService(repo Repository, files *FileStore) *Service {
	return &Service{repo: repo, files: files}
}

type SaveInput struct {
	Student      string
	AssignmentID string
	Filename     string
	Content      io.Reader
}

func (s *Service) SaveSubmission(ctx context.Context, in SaveInput) (Submission, error) {
	if in.Student == "" {
		return Submission{}, shared.NewAppError("invalid_input", "student is required", 400)
	}
	if in.AssignmentID == "" {
		return Submission{}, shared.NewAppError("invalid_input", "assignment_id is required", 400)
	}
	if in.Filename == "" {
		return Submission{}, shared.NewAppError("invalid_input", "filename is required", 400)
	}

	fileID := shared.NewID()
	size, err := s.files.Save(fileID, in.Content)
	if err != nil {
		return Submission{}, fmt.Errorf("save file: %w", err)
	}

	sub := Submission{
		SubmissionID: shared.NewID(),
		FileID:       fileID,
		Student:      in.Student,
		AssignmentID: in.AssignmentID,
		Filename:     in.Filename,
		Size:         size,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.repo.Save(sub); err != nil {
		_ = s.files.Delete(fileID)
		return Submission{}, fmt.Errorf("save submission: %w", err)
	}

	return sub, nil
}

func (s *Service) GetSubmission(id string) (Submission, error) {
	sub, ok := s.repo.ByID(id)
	if !ok {
		return Submission{}, shared.NewAppError("not_found", "submission not found", 404)
	}

	return sub, nil
}

func (s *Service) GetByFileID(fileID string) (Submission, error) {
	sub, ok := s.repo.ByFileID(fileID)
	if !ok {
		return Submission{}, shared.NewAppError("not_found", "file not found", 404)
	}

	return sub, nil
}

func (s *Service) OpenFileByID(fileID string) (Submission, io.ReadCloser, error) {
	sub, err := s.GetByFileID(fileID)
	if err != nil {
		return Submission{}, nil, err
	}

	rc, err := s.files.Open(fileID)
	if err != nil {
		if os.IsNotExist(err) {
			return Submission{}, nil, shared.NewAppError("file_missing", "file content missing on disk", 500)
		}
		return Submission{}, nil, fmt.Errorf("open file: %w", err)
	}

	return sub, rc, nil
}
