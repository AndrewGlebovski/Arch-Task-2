package clients

import (
	"glebovski/fizbuild/internal/shared"
	"net/http"
)

var (
	ErrStoreUnavailable = shared.NewAppError(
		"store_unavailable",
		"file store service is unavailable",
		http.StatusServiceUnavailable,
	)
	ErrAnalyzeUnavailable = shared.NewAppError(
		"analyze_unavailable",
		"file analyze service is unavailable",
		http.StatusServiceUnavailable,
	)
)
