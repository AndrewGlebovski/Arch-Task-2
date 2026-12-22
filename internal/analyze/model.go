package analyze

import (
	"glebovski/fizbuild/internal/contracts"
)

type CheckResult = contracts.CheckResult

type Report = contracts.Report

const (
	StatusOK      = contracts.StatusOK
	StatusWarning = contracts.StatusWarning
	StatusFailed  = contracts.StatusFailed
)
