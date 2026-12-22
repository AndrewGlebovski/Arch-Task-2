package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"glebovski/fizbuild/internal/contracts"
	"glebovski/fizbuild/internal/shared"
)

type AnalyzeClient struct {
	baseURL string
	http    *http.Client
}

func NewAnalyzeClient(baseURL string) *AnalyzeClient {
	return &AnalyzeClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *AnalyzeClient) UpsertReport(ctx context.Context, submissionID string) (contracts.Report, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut,
		c.baseURL+"/api/v1/reports/"+url.PathEscape(submissionID), nil)
	if err != nil {
		return contracts.Report{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return contracts.Report{}, ErrAnalyzeUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var rep contracts.Report
		if err := json.NewDecoder(resp.Body).Decode(&rep); err != nil {
			return contracts.Report{}, fmt.Errorf("decode report: %w", err)
		}
		return rep, nil
	}
	return contracts.Report{}, shared.TranslateDownstreamError(resp, "analyze")
}

func (c *AnalyzeClient) GetReport(ctx context.Context, submissionID string) (contracts.Report, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		c.baseURL+"/api/v1/reports/"+url.PathEscape(submissionID), nil)
	if err != nil {
		return contracts.Report{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return contracts.Report{}, ErrAnalyzeUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		var rep contracts.Report
		if err := json.NewDecoder(resp.Body).Decode(&rep); err != nil {
			return contracts.Report{}, fmt.Errorf("decode report: %w", err)
		}
		return rep, nil
	}
	return contracts.Report{}, shared.TranslateDownstreamError(resp, "analyze")
}

func (c *AnalyzeClient) ListByAssignment(ctx context.Context, assignmentID string) (contracts.AssignmentReports, error) {
	u := c.baseURL + "/api/v1/assignments/" + url.PathEscape(assignmentID) + "/reports"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return contracts.AssignmentReports{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return contracts.AssignmentReports{}, ErrAnalyzeUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		var out contracts.AssignmentReports
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			return contracts.AssignmentReports{}, fmt.Errorf("decode reports: %w", err)
		}
		return out, nil
	}
	return contracts.AssignmentReports{}, shared.TranslateDownstreamError(resp, "analyze")
}

func (c *AnalyzeClient) HealthCheck(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return false
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}
