package gateway

import (
	"errors"
	"log/slog"
	"net/http"

	"glebovski/fizbuild/internal/clients"
	"glebovski/fizbuild/internal/shared"
)

const maxUploadBytes = 50 << 20 // 50 MB

type Handler struct {
	orch    *Orchestrator
	store   *clients.StoreClient
	analyze *clients.AnalyzeClient
}

func NewHandler(orch *Orchestrator, store *clients.StoreClient, analyze *clients.AnalyzeClient) *Handler {
	return &Handler{orch: orch, store: store, analyze: analyze}
}

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/submissions", h.submit)
	mux.HandleFunc("GET /api/v1/submissions/{id}", h.getSubmission)
	mux.HandleFunc("POST /api/v1/submissions/{id}/reanalyze", h.reanalyze)
	mux.HandleFunc("GET /api/v1/assignments/{assignment_id}/reports", h.assignmentReports)
	mux.HandleFunc("GET /health", h.health)
	return mux
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+4096)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			shared.WriteError(w, shared.NewAppError("file_too_large", "file exceeds maximum allowed size", http.StatusRequestEntityTooLarge))
			return
		}
		shared.WriteError(w, shared.NewAppError("invalid_multipart", "invalid multipart form: "+err.Error(), http.StatusBadRequest))
		return
	}

	student := r.FormValue("student")
	assignmentID := r.FormValue("assignment_id")
	if student == "" || assignmentID == "" {
		shared.WriteError(w, shared.NewAppError("invalid_input", "student and assignment_id are required", http.StatusBadRequest))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		shared.WriteError(w, shared.NewAppError("missing_file", "file field is required", http.StatusBadRequest))
		return
	}
	defer file.Close()

	result, err := h.orch.Submit(r.Context(), SubmitInput{
		Student:      student,
		AssignmentID: assignmentID,
		Filename:     header.Filename,
		Content:      file,
	})
	if err != nil {
		var se *SubmitError
		if errors.As(err, &se) && se.Submission.SubmissionID != "" {
			writeAnalysisFailed(w, se.Submission.SubmissionID, se.Err)
			return
		}
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusCreated, result)
}

func (h *Handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	view, err := h.orch.GetSubmission(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, view)
}

func (h *Handler) reanalyze(w http.ResponseWriter, r *http.Request) {
	result, err := h.orch.Reanalyze(r.Context(), r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) assignmentReports(w http.ResponseWriter, r *http.Request) {
	resp, err := h.orch.AssignmentReports(r.Context(), r.PathValue("assignment_id"))
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	shared.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeAnalysisFailed(w http.ResponseWriter, submissionID string, err error) {
	var appErr *shared.AppError
	if !errors.As(err, &appErr) {
		slog.Error("analysis failed with unexpected error", "err", err, "submission_id", submissionID)
		appErr = shared.NewAppError("analysis_failed", "analysis failed", http.StatusInternalServerError)
	}

	body := map[string]any{
		"error": map[string]any{
			"code":          appErr.Code,
			"message":       appErr.Message,
			"submission_id": submissionID,
		},
	}

	shared.WriteJSON(w, appErr.HTTPStatus, body)
}
