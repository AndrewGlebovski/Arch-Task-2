package shared

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write json", "err", err)
	}
}

func WriteError(w http.ResponseWriter, err error) {
	var appErr *AppError

	if errors.As(err, &appErr) {
		WriteJSON(w, appErr.HTTPStatus, errorEnvelope{
			Error: errorBody{Code: appErr.Code, Message: appErr.Message},
		})
		return
	}

	slog.Error("unhandled error", "err", err)

	WriteJSON(w, http.StatusInternalServerError, errorEnvelope{
		Error: errorBody{Code: "internal_error", Message: "internal server error"},
	})
}

func ReadJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)

	if err := dec.Decode(dst); err != nil {
		return NewAppError("invalid_json", "invalid request body: "+err.Error(), http.StatusBadRequest)
	}

	return nil
}
