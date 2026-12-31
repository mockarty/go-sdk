// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"fmt"
	"net/url"

	"github.com/mockarty/go-sdk/dto"
)

// CollectionAPI provides methods for managing API Tester collections.
type CollectionAPI struct {
	client *Client
}

// Collection represents an API tester collection.
type Collection struct {
	ID             string         `json:"id"`
	Namespace      string         `json:"namespace"`
	UserID         string         `json:"userId"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	Protocol       string         `json:"protocol"`
	CollectionType string         `json:"collectionType"`
	IsShared       bool           `json:"isShared"`
	Metadata       map[string]any `json:"metadata"`
	CreatedAt      string         `json:"createdAt"`
	UpdatedAt      string         `json:"updatedAt"`
}

// TestRunResult represents the result of executing a test collection.
type TestRunResult struct {
	ID           string                    `json:"id"`
	CollectionID string                    `json:"collectionId"`
	Status       string                    `json:"status"` // "running", "completed", "failed"
	TotalTests   int                       `json:"totalTests"`
	PassedTests  int                       `json:"passedTests"`
	FailedTests  int                       `json:"failedTests"`
	SkippedTests int                       `json:"skippedTests"`
	Duration     int64                     `json:"duration"` // nanoseconds (collection report wire format)
	Results      []TestResult              `json:"results,omitempty"`
	Metadata     map[string]any            `json:"metadata,omitempty"`
	Report       *dto.CollectionTestReport `json:"report,omitempty"`
	StartedAt    string                    `json:"startedAt"`
	CompletedAt  string                    `json:"completedAt,omitempty"`
}

// TestResult represents the result of a single test step.
type TestResult struct {
	ID          string         `json:"id"`
	RequestName string         `json:"requestName"`
	Status      string         `json:"status"` // "passed", "failed", "skipped", "error"
	Duration    int64          `json:"duration"`
	Assertions  []Assertion    `json:"assertions,omitempty"`
	Error       string         `json:"error,omitempty"`
	Request     map[string]any `json:"request,omitempty"`
	Response    map[string]any `json:"response,omitempty"`
}

// Assertion represents a single test assertion.
type Assertion struct {
	Name     string `json:"name"`
	Expected string `json:"expected,omitempty"`
	Actual   string `json:"actual,omitempty"`
	Message  string `json:"message,omitempty"`
	Passed   bool   `json:"passed"`
	Skipped  bool   `json:"skipped,omitempty"`
}

// List returns all collections accessible in the configured namespace.
func (a *CollectionAPI) List(ctx context.Context) ([]Collection, error) {
	params := url.Values{}
	if a.client.namespace != "" {
		params.Set("namespace", a.client.namespace)
	}

	path := "/api/v1/api-tester/collections"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var collections []Collection
	if err := a.client.do(ctx, "GET", path, nil, &collections); err != nil {
		return nil, err
	}
	return collections, nil
}

// Get retrieves a collection by ID.
func (a *CollectionAPI) Get(ctx context.Context, id string) (*Collection, error) {
	var col Collection
	if err := a.client.do(ctx, "GET", "/api/v1/api-tester/collections/"+url.PathEscape(id), nil, &col); err != nil {
		return nil, err
	}
	return &col, nil
}

// RunAgainstMocks is the only value accepted by WithRunAgainst: the
// collection's HTTP requests are sent to Mockarty's own mocks instead of the
// saved request URLs.
const RunAgainstMocks = "mocks"

// CollectionExecuteOption tunes a single Execute / ExecuteMultiple call.
type CollectionExecuteOption func(*collectionExecuteOptions)

type collectionExecuteOptions struct {
	runAgainstSet bool
	runAgainst    string
}

// WithRunAgainst opts a collection execution into a specific target. The only
// accepted value is RunAgainstMocks ("mocks"); any other value is rejected
// client-side before a request is sent. Omitting the option keeps the default
// behaviour (run against the saved request URLs).
func WithRunAgainst(target string) CollectionExecuteOption {
	return func(o *collectionExecuteOptions) {
		o.runAgainstSet = true
		o.runAgainst = target
	}
}

func resolveCollectionExecuteOptions(opts []CollectionExecuteOption) (collectionExecuteOptions, error) {
	var cfg collectionExecuteOptions
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&cfg)
	}
	if cfg.runAgainstSet && cfg.runAgainst != RunAgainstMocks {
		return cfg, fmt.Errorf("collections: unsupported runAgainst %q (only %q is accepted)", cfg.runAgainst, RunAgainstMocks)
	}
	return cfg, nil
}

// Execute runs a test collection and returns the results.
// Pass WithRunAgainst(RunAgainstMocks) to run against Mockarty's own mocks.
func (a *CollectionAPI) Execute(ctx context.Context, id string, opts ...CollectionExecuteOption) (*TestRunResult, error) {
	cfg, err := resolveCollectionExecuteOptions(opts)
	if err != nil {
		return nil, err
	}
	// Without the option the request stays body-less, exactly as before the
	// option existed.
	var body any
	if cfg.runAgainstSet {
		body = struct {
			RunAgainst string `json:"runAgainst"`
		}{RunAgainst: cfg.runAgainst}
	}

	var result TestRunResult
	if err := a.client.do(ctx, "POST", "/api/v1/api-tester/collections/"+url.PathEscape(id)+"/execute", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ExecuteMultiple queues a combined run of multiple collections.
// The admin answers 202 with the queued run (ID set, Status "queued");
// poll TestRuns().Get(ctx, result.ID) until the run leaves queued/running.
// Pass WithRunAgainst(RunAgainstMocks) to run against Mockarty's own mocks.
func (a *CollectionAPI) ExecuteMultiple(ctx context.Context, ids []string, opts ...CollectionExecuteOption) (*TestRunResult, error) {
	cfg, err := resolveCollectionExecuteOptions(opts)
	if err != nil {
		return nil, err
	}
	body := struct {
		CollectionIDs []string `json:"collectionIds"`
		RunAgainst    string   `json:"runAgainst,omitempty"`
	}{CollectionIDs: ids, RunAgainst: cfg.runAgainst}

	var result TestRunResult
	if err := a.client.do(ctx, "POST", "/api/v1/api-tester/collections/execute-multiple", body, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Export exports a collection as JSON bytes (Postman-compatible format).
func (a *CollectionAPI) Export(ctx context.Context, id string) ([]byte, error) {
	data, err := a.client.doJSON(ctx, "GET", "/api/v1/api-tester/collections/"+url.PathEscape(id)+"/export", nil)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Create creates a new collection.
func (a *CollectionAPI) Create(ctx context.Context, col *Collection) (*Collection, error) {
	if col.Namespace == "" && a.client.namespace != "" {
		col.Namespace = a.client.namespace
	}
	var result Collection
	if err := a.client.do(withRequestNamespace(ctx, col.Namespace), "POST", "/api/v1/api-tester/collections", col, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates an existing collection by ID.
func (a *CollectionAPI) Update(ctx context.Context, id string, col *Collection) (*Collection, error) {
	var result Collection
	if err := a.client.do(withRequestNamespace(ctx, col.Namespace), "PUT", "/api/v1/api-tester/collections/"+url.PathEscape(id), col, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Delete deletes a collection by ID.
func (a *CollectionAPI) Delete(ctx context.Context, id string) error {
	return a.client.do(ctx, "DELETE", "/api/v1/api-tester/collections/"+url.PathEscape(id), nil, nil)
}

// Duplicate duplicates a collection by ID.
func (a *CollectionAPI) Duplicate(ctx context.Context, id string) (*Collection, error) {
	var result Collection
	if err := a.client.do(ctx, "POST", "/api/v1/api-tester/collections/"+url.PathEscape(id)+"/duplicate", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// BatchDelete deletes multiple collections by their IDs.
func (a *CollectionAPI) BatchDelete(ctx context.Context, ids []string) error {
	body := struct {
		IDs []string `json:"ids"`
	}{IDs: ids}
	return a.client.do(ctx, "DELETE", "/api/v1/api-tester/collections/batch", body, nil)
}
