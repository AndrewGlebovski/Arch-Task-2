package store

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"glebovski/fizbuild/internal/shared"
)

const maxUploadBytes = 50 << 20 // 50 MB

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/files", h.saveFile)
	mux.HandleFunc("GET /api/v1/files/{id}", h.getFileMeta)
	mux.HandleFunc("GET /api/v1/files/{id}/raw", h.getFileRaw)
	mux.HandleFunc("GET /api/v1/submissions/{id}", h.getSubmission)
	mux.HandleFunc("GET /health", h.health)
	return mux
}

func (h *Handler) saveFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes+4096)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		shared.WriteError(w, shared.NewAppError("invalid_multipart", "invalid multipart form: "+err.Error(), http.StatusBadRequest))
		return
	}

	student := r.FormValue("student")
	assignmentID := r.FormValue("assignment_id")
	file, header, err := r.FormFile("file")
	if err != nil {
		shared.WriteError(w, shared.NewAppError("missing_file", "file field is required", http.StatusBadRequest))
		return
	}
	defer file.Close()

	sub, err := h.svc.SaveSubmission(r.Context(), SaveInput{
		Student:      student,
		AssignmentID: assignmentID,
		Filename:     header.Filename,
		Content:      file,
	})
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusCreated, sub)
}

func (h *Handler) getFileMeta(w http.ResponseWriter, r *http.Request) {
	sub, err := h.svc.GetByFileID(r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, sub)
}

func (h *Handler) getFileRaw(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	sub, rc, err := h.svc.OpenFileByID(id)
	if err != nil {
		shared.WriteError(w, err)
		return
	}
	defer rc.Close()

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(sub.Size, 10))
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, sub.Filename))
	w.WriteHeader(http.StatusOK)
	if _, err := io.Copy(w, rc); err != nil {
		slog.Error("stream file to client", "err", err, "file_id", id)
	}
}

func (h *Handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	sub, err := h.svc.GetSubmission(r.PathValue("id"))
	if err != nil {
		shared.WriteError(w, err)
		return
	}

	shared.WriteJSON(w, http.StatusOK, sub)
}

func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	shared.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
