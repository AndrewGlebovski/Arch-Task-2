package shared

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func TranslateDownstreamError(resp *http.Response, service string) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))

	var env struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &env); err == nil && env.Error.Code != "" {
		return NewAppError(env.Error.Code, env.Error.Message, resp.StatusCode)
	}
	if resp.StatusCode >= 500 {
		return NewAppError(
			service+"_error",
			fmt.Sprintf("%s returned %d", service, resp.StatusCode),
			http.StatusBadGateway,
		)
	}
	return NewAppError(
		"downstream_error",
		fmt.Sprintf("%s returned %d", service, resp.StatusCode),
		resp.StatusCode,
	)
}
