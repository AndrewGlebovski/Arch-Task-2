package analyze

import (
	"net/http"

	"glebovski/fizbuild/internal/shared"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("PUT /api/v1/reports/{submission_id}", h.upsertReport)
	mux.HandleFunc("GET /api/v1/reports/{submission_id}", h.getReport)
	mux.HandleFunc("GET /api/v1/assignments/{assignment_id}/reports", h.listReports)
	mux.HandleFunc("GET /health", h.health)
	return mux
}

func (h *Handler) upsertReport(w http.ResponseWriter, r *http.Request) {
	rep, err := h.svc.Analyze(r.Context(), r.PathValue("submission_id"))
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, rep)
}

func (h *Handler) getReport(w http.ResponseWriter, r *http.Request) {
	rep, err := h.svc.GetReport(r.PathValue("submission_id"))
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, rep)
}

func (h *Handler) listReports(w http.ResponseWriter, r *http.Request) {
	assignmentID := r.PathValue("assignment_id")

	reports := h.svc.ListByAssignment(assignmentID)

	shared.WriteJSON(w, http.StatusOK, map[string]any{
		"assignment_id": assignmentID,
		"total":         len(reports),
		"reports":       reports,
	})
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	shared.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
