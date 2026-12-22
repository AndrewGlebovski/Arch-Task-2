package analyze

import (
	"sync"

	"glebovski/fizbuild/internal/shared"
)

type Repository interface {
	Save(Report) error
	Upsert(Report) error
	ByID(submissionID string) (Report, bool)
	ByAssignment(assignmentID string) []Report
}

type MemoryRepo struct {
	mu       sync.RWMutex
	reports  map[string]Report   // submission_id -> Report
	byAssign map[string][]string // assignment_id -> []submission_id
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{
		reports:  make(map[string]Report),
		byAssign: make(map[string][]string),
	}
}

func (r *MemoryRepo) Save(rep Report) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.reports[rep.SubmissionID]; exists {
		return shared.ErrConflict
	}
	r.reports[rep.SubmissionID] = rep
	r.byAssign[rep.AssignmentID] = append(r.byAssign[rep.AssignmentID], rep.SubmissionID)
	return nil
}

func (r *MemoryRepo) Upsert(rep Report) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.reports[rep.SubmissionID]; !exists {
		r.byAssign[rep.AssignmentID] = append(r.byAssign[rep.AssignmentID], rep.SubmissionID)
	}
	r.reports[rep.SubmissionID] = rep
	return nil
}

func (r *MemoryRepo) ByID(submissionID string) (Report, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rep, ok := r.reports[submissionID]
	return rep, ok
}

func (r *MemoryRepo) ByAssignment(assignmentID string) []Report {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := r.byAssign[assignmentID]
	out := make([]Report, 0, len(ids))
	for _, sid := range ids {
		if rep, ok := r.reports[sid]; ok {
			out = append(out, rep)
		}
	}
	return out
}
