// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// MockAPI provides methods to manage mocks.
type MockAPI struct {
	client *Client
}

// ListMocksOptions configures the List request.
type ListMocksOptions struct {
	Namespace  string
	Tags       []string
	Search     string
	FolderID   string
	Protocol   string
	Offset     int
	Limit      int
	OnlyActive bool
}

// LogsOptions configures the Logs request.
type LogsOptions struct {
	Limit  int
	Offset int
}

// PluginProtocol describes one active plugin-supplied wire codec. The host
// serves it through the unified listener and routes decoded messages to
// ordinary Socket mocks using ServerName.
type PluginProtocol struct {
	Key          string `json:"key"`
	Name         string `json:"name"`
	Description  string `json:"description,omitempty"`
	Transport    string `json:"transport"`
	Magic        string `json:"magic"`
	PluginID     string `json:"pluginId"`
	MockProtocol string `json:"mockProtocol"`
	ServerName   string `json:"serverName"`
}

// PluginProtocolCatalogue is returned by ListPluginProtocols.
type PluginProtocolCatalogue struct {
	Protocols []PluginProtocol `json:"protocols"`
	Listener  string           `json:"listener"`
	Usage     string           `json:"usage"`
	Count     int              `json:"count"`
}

// CreateOption tunes a Create call. Use CreateNew or Overwrite to resolve a
// duplicate-entity (HTTP 409) conflict when a similar mock already exists
// (same endpoint, possibly different conditions).
type CreateOption func(*createOptions)

type createOptions struct {
	intent string
}

// CreateNew forces creating a brand-new mock even when a similar one exists,
// instead of getting a 409 duplicate_entity conflict. Use it to seed several
// condition-differentiated mocks on the same route/method.
func CreateNew() CreateOption { return func(o *createOptions) { o.intent = "create_new" } }

// Overwrite replaces the existing duplicate in place (reusing its id) instead
// of getting a 409. The server still guards against a concurrent modification.
func Overwrite() CreateOption { return func(o *createOptions) { o.intent = "overwrite" } }

// Create creates a new mock or overwrites an existing one with the same ID.
// When a similar mock already exists the server returns 409 duplicate_entity;
// pass CreateNew() or Overwrite() to resolve the conflict.
func (a *MockAPI) Create(ctx context.Context, mock *Mock, opts ...CreateOption) (*SaveMockResponse, error) {
	if mock.Namespace == "" && a.client.namespace != "" {
		mock.Namespace = a.client.namespace
	}

	var co createOptions
	for _, o := range opts {
		o(&co)
	}
	path := "/api/v1/mocks"
	if co.intent != "" {
		path += "?intent=" + url.QueryEscape(co.intent)
	}

	var resp SaveMockResponse
	if err := a.client.do(ctx, "POST", path, mock, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Get retrieves a mock by ID.
func (a *MockAPI) Get(ctx context.Context, id string) (*Mock, error) {
	var mock Mock
	if err := a.client.do(ctx, "GET", "/api/v1/mocks/"+url.PathEscape(id), nil, &mock); err != nil {
		return nil, err
	}
	return &mock, nil
}

// List retrieves a list of mocks filtered by the given options.
func (a *MockAPI) List(ctx context.Context, opts *ListMocksOptions) (*MockListResponse, error) {
	params := url.Values{}

	// Default page size matches the Python/Java SDKs (Page.limit = 50) so a
	// bare List(ctx, nil) returns an identical first page across all three
	// SDKs. Callers page further via opts.Offset / opts.Limit.
	namespace := a.client.namespace
	offset, limit := 0, 50
	if opts != nil {
		if opts.Namespace != "" {
			namespace = opts.Namespace
		}
		if len(opts.Tags) > 0 {
			params.Set("tags", strings.Join(opts.Tags, ","))
		}
		if opts.Search != "" {
			params.Set("search", opts.Search)
		}
		if opts.FolderID != "" {
			params.Set("folderId", opts.FolderID)
		}
		if opts.Protocol != "" {
			params.Set("protocol", opts.Protocol)
		}
		if opts.OnlyActive {
			params.Set("onlyActive", "true")
		}
		if opts.Offset > 0 {
			offset = opts.Offset
		}
		if opts.Limit > 0 {
			limit = opts.Limit
		}
	}
	if namespace != "" {
		params.Set("namespace", namespace)
	}
	params.Set("offset", strconv.Itoa(offset))
	params.Set("limit", strconv.Itoa(limit))

	path := "/api/v1/mocks"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var resp MockListResponse
	if err := a.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListPluginProtocols lists plugin-supplied protocol codecs active in the
// requested namespace. An empty namespace uses the client's default.
func (a *MockAPI) ListPluginProtocols(ctx context.Context, namespace string) (*PluginProtocolCatalogue, error) {
	if namespace == "" {
		namespace = a.client.namespace
	}
	path := "/api/v1/plugin-protocols"
	if namespace != "" {
		path += "?namespace=" + url.QueryEscape(namespace)
	}
	var resp PluginProtocolCatalogue
	if err := a.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Update updates a mock by ID. The mock.ID field is used if id is empty.
//
// This is a full replacement (POST with the same ID). Use Update — not
// Patch — to change the response, conditions, or any field other than tags:
// the admin's PATCH handler binds only {"tags": [...]} and ignores the rest.
func (a *MockAPI) Update(ctx context.Context, id string, mock *Mock) (*Mock, error) {
	if id != "" {
		mock.ID = id
	}
	resp, err := a.Create(ctx, mock)
	if err != nil {
		return nil, err
	}
	return &resp.Mock, nil
}

// Delete soft-deletes a mock by ID.
func (a *MockAPI) Delete(ctx context.Context, id string) error {
	return a.client.do(ctx, "DELETE", "/api/v1/mocks/"+url.PathEscape(id), nil, nil)
}

// GetChain returns all mocks in a chain by chain ID. 3-language parity: Python
// mocks.get_chain / Java mocks.getChain — the Go SDK was missing chain ops.
func (a *MockAPI) GetChain(ctx context.Context, chainID string) ([]*Mock, error) {
	var mocks []*Mock
	if err := a.client.do(ctx, "GET", "/api/v1/mocks/chains/"+url.PathEscape(chainID), nil, &mocks); err != nil {
		return nil, err
	}
	return mocks, nil
}

// DeleteChain deletes every mock in a chain by chain ID. Parity with Python
// mocks.delete_chain / Java mocks.deleteChain.
func (a *MockAPI) DeleteChain(ctx context.Context, chainID string) error {
	return a.client.do(ctx, "DELETE", "/api/v1/mocks/chains/"+url.PathEscape(chainID), nil, nil)
}

// Purge permanently deletes a mock by ID (bypasses the recycle bin). Parity
// with Python mocks.purge / Java mocks.purge.
func (a *MockAPI) Purge(ctx context.Context, id string) error {
	return a.client.do(ctx, "DELETE", "/api/v1/mocks/"+url.PathEscape(id)+"/purge", nil, nil)
}

// Restore restores a soft-deleted mock by ID (uses batch/restore endpoint).
//
// Wire shape: server's batch endpoints read the ID list from the
// `mockIds` field, NOT `ids`. The older SDK shape sent `ids` and
// every Restore call 400'd with 'at least one mock ID is required'.
func (a *MockAPI) Restore(ctx context.Context, id string) error {
	body := struct {
		MockIds []string `json:"mockIds"`
	}{MockIds: []string{id}}
	return a.client.do(ctx, "POST", "/api/v1/mocks/batch/restore", body, nil)
}

// BatchCreate creates multiple mocks in one call.
//
// Wire shape: server expects `{"mocks": [...]}` envelope, NOT a bare
// array. Old SDK sent the array and got 400 'mocks field must be an
// array' (server tried to bind into a map and failed).
func (a *MockAPI) BatchCreate(ctx context.Context, mocks []*Mock) error {
	if len(mocks) == 0 {
		return nil
	}
	if ctx == nil {
		return fmt.Errorf("mockarty: context is required")
	}
	items := make([]Mock, len(mocks))
	expected := make(map[string]int, len(mocks))
	for i, m := range mocks {
		if m == nil {
			return fmt.Errorf("mockarty: missing mock at index %d", i)
		}
		items[i] = *m
		if items[i].Namespace == "" {
			items[i].Namespace = a.client.namespace
		}
		if m.ID != "" {
			expected[m.ID]++
		}
	}
	// A dropped reply can follow a committed write. The caller can reconcile
	// the list before deciding which items still need to be sent.
	ctx = context.WithValue(ctx, nonReplayableRequestKey{}, true)
	data, err := a.client.doJSON(ctx, "POST", "/api/v1/mocks/batch", map[string]any{"mocks": items})
	if err != nil {
		return err
	}
	var saved struct {
		Success *bool             `json:"success"`
		Created int               `json:"created"`
		IDs     json.RawMessage   `json:"createdIds"`
		Skipped int               `json:"skipped"`
		Missing []json.RawMessage `json:"skippedMocks"`
		Errors  []string          `json:"errors"`
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("mockarty: decode mock batch receipt: %w", err)
	}
	if (saved.Success != nil && !*saved.Success) || saved.Created != len(items) || saved.Skipped != 0 || len(saved.Missing) != 0 || len(saved.Errors) != 0 {
		return fmt.Errorf("mockarty: incomplete mock batch (%d of %d created), verify saved IDs before retrying", saved.Created, len(items))
	}
	if saved.IDs == nil {
		return nil
	} // Older servers only returned the count.
	var ids []string
	if err := json.Unmarshal(saved.IDs, &ids); err != nil || len(ids) != len(items) {
		return fmt.Errorf("mockarty: incomplete mock batch IDs")
	}
	for _, id := range ids {
		if id == "" {
			return fmt.Errorf("mockarty: empty mock batch ID")
		}
		if expected[id] == 1 {
			delete(expected, id)
		} else if expected[id] > 0 {
			expected[id]--
		}
	}
	if len(expected) != 0 {
		return fmt.Errorf("mockarty: unexpected mock batch IDs")
	}
	return nil
}

// BatchDelete soft-deletes multiple mocks by their IDs.
//
// Wire shape: server reads `mockIds` (not `ids`).
func (a *MockAPI) BatchDelete(ctx context.Context, ids []string) error {
	body := struct {
		MockIds []string `json:"mockIds"`
	}{MockIds: ids}
	return a.client.do(ctx, "DELETE", "/api/v1/mocks/batch", body, nil)
}

// BatchRestore restores multiple soft-deleted mocks.
//
// Wire shape: server reads `mockIds` (not `ids`).
func (a *MockAPI) BatchRestore(ctx context.Context, ids []string) error {
	body := struct {
		MockIds []string `json:"mockIds"`
	}{MockIds: ids}
	return a.client.do(ctx, "POST", "/api/v1/mocks/batch/restore", body, nil)
}

// Logs retrieves request logs for a mock.
func (a *MockAPI) Logs(ctx context.Context, id string, opts *LogsOptions) (*MockLogs, error) {
	params := url.Values{}
	if opts != nil {
		if opts.Limit > 0 {
			params.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.Offset > 0 {
			params.Set("offset", strconv.Itoa(opts.Offset))
		}
	}

	path := "/api/v1/mocks/" + url.PathEscape(id) + "/logs"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var logs MockLogs
	if err := a.client.do(ctx, "GET", path, nil, &logs); err != nil {
		return nil, err
	}
	return &logs, nil
}

// MockVersion is one entry of a mock's version history. The server stores the
// mock body of every revision alongside the revision metadata, so a version row
// is NOT a Mock — the mock itself hangs off the Mock field. Decoding these rows
// straight into Mock silently produced entries whose ID was the version-row id
// and whose body was empty.
type MockVersion struct {
	// Mock is the mock body as it was at this revision.
	Mock            *Mock    `json:"mock,omitempty"`
	ClosedAt        *int64   `json:"closed_at,omitempty"`
	ModifiedBy      *string  `json:"modified_by,omitempty"`
	ModifiedByEmail *string  `json:"modified_by_email,omitempty"`
	CreatedBy       *string  `json:"created_by,omitempty"`
	CreatedByEmail  *string  `json:"created_by_email,omitempty"`
	Environment     *string  `json:"environment,omitempty"`
	ID              string   `json:"id,omitempty"`
	MockID          string   `json:"mock_id,omitempty"`
	LifecycleState  string   `json:"lifecycle_state,omitempty"`
	Tags            []string `json:"tags,omitempty"`
	CreatedAt       int64    `json:"created_at,omitempty"`
	// Version is the revision number used by GetVersion / RestoreVersion.
	Version int `json:"version"`
}

// ListVersions returns the version history for a mock, newest first.
//
// Wire shape: server returns `{mock_id, versions: [...], count}`.
// The SDK unwraps the envelope and returns the slice.
func (a *MockAPI) ListVersions(ctx context.Context, id string) ([]*MockVersion, error) {
	var env struct {
		Versions []*MockVersion `json:"versions"`
	}
	if err := a.client.do(ctx, "GET", "/api/v1/mocks/"+url.PathEscape(id)+"/versions", nil, &env); err != nil {
		return nil, err
	}
	return env.Versions, nil
}

// GetVersion returns a specific revision of a mock.
//
// Wire shape: server returns `{version: {...}, previous_version: {...}}` —
// the envelope is unwrapped here. Use GetVersionWithPrevious when the preceding
// revision is needed for a diff.
func (a *MockAPI) GetVersion(ctx context.Context, id, version string) (*MockVersion, error) {
	current, _, err := a.GetVersionWithPrevious(ctx, id, version)
	return current, err
}

// GetVersionWithPrevious returns a revision together with the one before it
// (nil for version 1), which is what a version diff needs.
func (a *MockAPI) GetVersionWithPrevious(ctx context.Context, id, version string) (current, previous *MockVersion, err error) {
	var env struct {
		Version         *MockVersion `json:"version"`
		PreviousVersion *MockVersion `json:"previous_version"`
	}
	path := "/api/v1/mocks/" + url.PathEscape(id) + "/versions/" + url.PathEscape(version)
	if err := a.client.do(ctx, "GET", path, nil, &env); err != nil {
		return nil, nil, err
	}
	if env.Version == nil {
		return nil, nil, fmt.Errorf("mockarty: mock %s has no version %s", id, version)
	}
	return env.Version, env.PreviousVersion, nil
}

// RestoreVersion restores a specific version of a mock.
func (a *MockAPI) RestoreVersion(ctx context.Context, id, version string) error {
	path := "/api/v1/mocks/" + url.PathEscape(id) + "/versions/" + url.PathEscape(version) + "/restore"
	return a.client.do(ctx, "POST", path, nil, nil)
}

// Patch partially updates a mock by ID.
//
// Only "tags" is applied: the admin's PATCH endpoint binds the
// {"tags": [...]} request shape and ignores every other field. A patch that
// carries only "response" (e.g. a new statusCode) is answered with HTTP 200
// {"message": "No updates applied", "mock": {...}} and the unchanged mock is
// returned — the edit is not silently applied. Use Update for a full
// replacement.
func (a *MockAPI) Patch(ctx context.Context, id string, patch map[string]any) (*Mock, error) {
	var resp SaveMockResponse
	if err := a.client.do(ctx, "PATCH", "/api/v1/mocks/"+url.PathEscape(id), patch, &resp); err != nil {
		return nil, err
	}
	return &resp.Mock, nil
}

// DeleteLogs deletes request logs for a mock.
func (a *MockAPI) DeleteLogs(ctx context.Context, id string) error {
	return a.client.do(ctx, "DELETE", "/api/v1/mocks/"+url.PathEscape(id)+"/logs", nil, nil)
}

// CopyToNamespace copies mocks to another namespace.
//
// Wire shape: server reads `mockIds` + `targetNamespace`.
func (a *MockAPI) CopyToNamespace(ctx context.Context, ids []string, targetNamespace string) error {
	body := struct {
		MockIds         []string `json:"mockIds"`
		TargetNamespace string   `json:"targetNamespace"`
	}{MockIds: ids, TargetNamespace: targetNamespace}
	return a.client.do(ctx, "POST", "/api/v1/mocks/copy-to-namespace", body, nil)
}

// MoveToFolder moves mocks to a folder.
//
// Wire shape: server's moveMocksToFolder handler reads `mockIds`
// + `folderId`. The earlier SDK sent `ids` and every call 400'd
// with 'no mock IDs provided'.
func (a *MockAPI) MoveToFolder(ctx context.Context, ids []string, folderID string) error {
	body := struct {
		MockIds  []string `json:"mockIds"`
		FolderID string   `json:"folderId"`
	}{MockIds: ids, FolderID: folderID}
	return a.client.do(ctx, "PATCH", "/api/v1/mocks/batch/move", body, nil)
}

// BatchUpdateTags add+remove tags on multiple mocks in one call.
//
// Wire shape: server expects `{mockIds, tagsToAdd, tagsToRemove}`.
// The single `tags` parameter is treated as "tags to add"; removing
// tags requires constructing the body manually via BatchTagsRequest
// (exported for advanced callers — see comment).
func (a *MockAPI) BatchUpdateTags(ctx context.Context, ids []string, tags []string) error {
	body := struct {
		MockIds      []string `json:"mockIds"`
		TagsToAdd    []string `json:"tagsToAdd"`
		TagsToRemove []string `json:"tagsToRemove"`
	}{MockIds: ids, TagsToAdd: tags}
	return a.client.do(ctx, "PATCH", "/api/v1/mocks/batch/tags", body, nil)
}
