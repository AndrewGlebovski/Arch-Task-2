package gateway

import (
	"context"
	"errors"
	"io"

	"glebovski/fizbuild/internal/clients"
	"glebovski/fizbuild/internal/shared"
)

type Orchestrator struct {
	store   *clients.StoreClient
	analyze *clients.AnalyzeClient
}

func NewOrchestrator(store *clients.StoreClient, analyze *clients.AnalyzeClient) *Orchestrator {
	return &Orchestrator{store: store, analyze: analyze}
}

type SubmitInput struct {
	Student      string
	AssignmentID string
	Filename     string
	Content      io.Reader
}

func (o *Orchestrator) Submit(ctx context.Context, in SubmitInput) (SubmitResult, error) {
	sub, err := o.store.SaveFile(ctx, in.Student, in.AssignmentID, in.Filename, in.Content)
	if err != nil {
		return SubmitResult{}, &SubmitError{Err: err}
	}

	rep, err := o.analyze.UpsertReport(ctx, sub.SubmissionID)
	if err != nil {
		return SubmitResult{}, &SubmitError{Err: err, Submission: sub}
	}

	return SubmitResult{Submission: sub, Report: rep}, nil
}

func (o *Orchestrator) Reanalyze(ctx context.Context, id string) (SubmitResult, error) {
	sub, err := o.store.GetSubmission(ctx, id)
	if err != nil {
		return SubmitResult{}, err
	}

	rep, err := o.analyze.UpsertReport(ctx, id)
	if err != nil {
		return SubmitResult{}, err
	}

	return SubmitResult{Submission: sub, Report: rep}, nil
}

func (o *Orchestrator) GetSubmission(ctx context.Context, id string) (SubmissionView, error) {
	sub, err := o.store.GetSubmission(ctx, id)
	if err != nil {
		return SubmissionView{}, err
	}

	view := SubmissionView{Submission: sub}

	rep, err := o.analyze.GetReport(ctx, id)
	if err == nil {
		view.Report = &rep
		return view, nil
	}

	var appErr *shared.AppError
	if errors.As(err, &appErr) {
		if appErr.Code == "not_found" {
			view.Warning = "report not found"
		} else {
			view.Warning = appErr.Code + ": " + appErr.Message
		}
	} else {
		view.Warning = err.Error()
	}

	return view, nil
}

func (o *Orchestrator) AssignmentReports(ctx context.Context, assignmentID string) (AssignmentReportsResponse, error) {
	list, err := o.analyze.ListByAssignment(ctx, assignmentID)
	if err != nil {
		return AssignmentReportsResponse{}, err
	}

	var success, failed int
	items := make([]AssignmentReportItem, 0, len(list.Reports))
	for _, r := range list.Reports {
		if r.Success {
			success++
		} else {
			failed++
		}
		items = append(items, AssignmentReportItem{
			SubmissionID: r.SubmissionID,
			Student:      r.Student,
			Status:       r.Status,
			Success:      r.Success,
			CreatedAt:    r.CreatedAt,
		})
	}
	return AssignmentReportsResponse{
		AssignmentID: assignmentID,
		Total:        len(list.Reports),
		SuccessCount: success,
		FailedCount:  failed,
		Submissions:  items,
	}, nil
}
