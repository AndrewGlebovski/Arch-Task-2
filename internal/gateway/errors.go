package gateway

import "glebovski/fizbuild/internal/contracts"

type SubmitError struct {
	Err        error
	Submission contracts.Submission
}

func (e *SubmitError) Error() string { return e.Err.Error() }
func (e *SubmitError) Unwrap() error { return e.Err }
