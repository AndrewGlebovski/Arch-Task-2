package store

import (
	"sync"

	"glebovski/fizbuild/internal/shared"
)

type Repository interface {
	Save(Submission) error
	ByID(id string) (Submission, bool)
	ByFileID(fileID string) (Submission, bool)
}

type MemoryRepo struct {
	mu          sync.RWMutex
	submissions map[string]Submission // submission_id -> Submission
	byFile      map[string]string     // file_id -> submission_id
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		submissions: make(map[string]Submission),
		byFile:      make(map[string]string),
	}
}

func (r *MemoryRepo) Save(s Submission) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.submissions[s.SubmissionID]; exists {
		return shared.ErrConflict
	}
	if _, exists := r.byFile[s.FileID]; exists {
		return shared.ErrConflict
	}
	r.submissions[s.SubmissionID] = s
	r.byFile[s.FileID] = s.SubmissionID
	return nil
}

func (r *MemoryRepo) ByID(id string) (Submission, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.submissions[id]
	return s, ok
}

func (r *MemoryRepo) ByFileID(fileID string) (Submission, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byFile[fileID]
	if !ok {
		return Submission{}, false
	}
	s, ok := r.submissions[id]
	return s, ok
}
