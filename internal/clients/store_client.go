package clients

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"glebovski/fizbuild/internal/contracts"
	"glebovski/fizbuild/internal/shared"
)

type StoreClient struct {
	baseURL string
	http    *http.Client
}

func NewStoreClient(baseURL string) *StoreClient {
	return &StoreClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 90 * time.Second},
	}
}

func (c *StoreClient) SaveFile(ctx context.Context, student, assignmentID, filename string, content io.Reader) (contracts.Submission, error) {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if err := mw.WriteField("student", student); err != nil {
		return contracts.Submission{}, fmt.Errorf("write student: %w", err)
	}
	if err := mw.WriteField("assignment_id", assignmentID); err != nil {
		return contracts.Submission{}, fmt.Errorf("write assignment_id: %w", err)
	}
	fw, err := mw.CreateFormFile("file", filename)
	if err != nil {
		return contracts.Submission{}, fmt.Errorf("create form file: %w", err)
	}
	if _, err := io.Copy(fw, content); err != nil {
		return contracts.Submission{}, fmt.Errorf("copy file to multipart: %w", err)
	}
	if err := mw.Close(); err != nil {
		return contracts.Submission{}, fmt.Errorf("close multipart: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/files", &buf)
	if err != nil {
		return contracts.Submission{}, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())

	resp, err := c.http.Do(req)
	if err != nil {
		return contracts.Submission{}, ErrStoreUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		var sub contracts.Submission
		if err := json.NewDecoder(resp.Body).Decode(&sub); err != nil {
			return contracts.Submission{}, fmt.Errorf("decode submission: %w", err)
		}
		return sub, nil
	}
	return contracts.Submission{}, shared.TranslateDownstreamError(resp, "store")
}

func (c *StoreClient) GetSubmission(ctx context.Context, id string) (contracts.Submission, error) {
	u := c.baseURL + "/api/v1/submissions/" + url.PathEscape(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return contracts.Submission{}, fmt.Errorf("build request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return contracts.Submission{}, ErrStoreUnavailable
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var sub contracts.Submission
		if err := json.NewDecoder(resp.Body).Decode(&sub); err != nil {
			return contracts.Submission{}, fmt.Errorf("decode submission: %w", err)
		}
		return sub, nil
	}
	return contracts.Submission{}, shared.TranslateDownstreamError(resp, "store")
}

func (c *StoreClient) DownloadFile(ctx context.Context, fileID string) (io.ReadCloser, error) {
	u := c.baseURL + "/api/v1/files/" + url.PathEscape(fileID) + "/raw"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, ErrStoreUnavailable
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return resp.Body, nil
	case http.StatusNotFound:
		resp.Body.Close()
		return nil, shared.NewAppError("file_not_found", "file not found in store", http.StatusNotFound)
	default:
		resp.Body.Close()
		return nil, shared.TranslateDownstreamError(resp, "store")
	}
}

func (c *StoreClient) HealthCheck(ctx context.Context) bool {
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
