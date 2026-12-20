// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestErrorEnvelopeNestedAndFlat(t *testing.T) {
	cases := []struct {
		name        string
		status      int
		body        string
		wantCode    string
		wantMessage string
		wantReason  string
		wantRunID   string
		wantReqID   string
	}{
		{
			name:        "nested approval gate refusal",
			status:      http.StatusForbidden,
			body:        `{"error":{"code":"approval_requires_human","message":"An approval gate is a person's decision.","changed":false,"subjectKind":"coder_mission","subjectId":"m1","decideUrl":"/ui/missions?mission=m1","humanAction":"A person with the approve permission decides this gate in the UI"}}`,
			wantCode:    "approval_requires_human",
			wantMessage: "An approval gate is a person's decision.",
		},
		{
			name:        "nested carries request id reason and run id",
			status:      http.StatusConflict,
			body:        `{"error":{"code":"conflict","message":"already decided","request_id":"req-nested","reason":"mock_id_unavailable","runId":"run-nested"}}`,
			wantCode:    "conflict",
			wantMessage: "already decided",
			wantReason:  "mock_id_unavailable",
			wantRunID:   "run-nested",
			wantReqID:   "req-nested",
		},
		{
			name:        "flat envelope keeps working",
			status:      http.StatusBadRequest,
			body:        `{"error":"human message","code":"validation","request_id":"req-flat","reason":"bad_input"}`,
			wantCode:    "validation",
			wantMessage: "human message",
			wantReason:  "bad_input",
			wantReqID:   "req-flat",
		},
		{
			name:        "legacy flat message fallback",
			status:      http.StatusNotFound,
			body:        `{"message":"legacy message"}`,
			wantCode:    "",
			wantMessage: "legacy message",
		},
		{
			name:        "non-json body stays readable",
			status:      http.StatusBadGateway,
			body:        "Bad Gateway",
			wantCode:    "",
			wantMessage: "Bad Gateway",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			client := NewClient(server.URL, WithNamespace("team-a"))
			var out map[string]any
			err := client.do(context.Background(), http.MethodGet, "/api/v1/probe", nil, &out)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %T %v, want *APIError", err, err)
			}
			if apiErr.StatusCode != tc.status {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, tc.status)
			}
			if apiErr.Code != tc.wantCode {
				t.Errorf("Code = %q, want %q", apiErr.Code, tc.wantCode)
			}
			if apiErr.Message != tc.wantMessage {
				t.Errorf("Message = %q, want %q", apiErr.Message, tc.wantMessage)
			}
			if apiErr.Reason != tc.wantReason {
				t.Errorf("Reason = %q, want %q", apiErr.Reason, tc.wantReason)
			}
			if apiErr.RunID != tc.wantRunID {
				t.Errorf("RunID = %q, want %q", apiErr.RunID, tc.wantRunID)
			}
			if apiErr.RequestID != tc.wantReqID {
				t.Errorf("RequestID = %q, want %q", apiErr.RequestID, tc.wantReqID)
			}
			if tc.wantCode != "" && !strings.Contains(err.Error(), tc.wantCode) {
				t.Errorf("Error() = %q, want code %q in the formatted error", err.Error(), tc.wantCode)
			}
			if !strings.Contains(err.Error(), tc.wantMessage) {
				t.Errorf("Error() = %q, want message %q in the formatted error", err.Error(), tc.wantMessage)
			}
		})
	}
}

func TestApproveMissionAPIKeyRefusalIsActionable(t *testing.T) {
	var method, path string
	var body map[string]bool
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		method, path = r.Method, r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"code":"approval_requires_human","message":"An approval gate is a person's decision: this call came from a programmatic credential, so nothing was read, reserved or changed.","changed":false,"subjectKind":"coder_mission","subjectId":"m-9","decideUrl":"/ui/missions?mission=m-9","humanAction":"A person with the approve permission decides this gate in the UI"}}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, WithNamespace("team-a"))
	_, err := client.CoderDelivery().ApproveMission(context.Background(), "m-9", true)
	if err == nil {
		t.Fatal("API-key ApproveMission returned a mission, want the human-decision 403")
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %T %v, want *APIError", err, err)
	}
	if apiErr.StatusCode != http.StatusForbidden {
		t.Errorf("StatusCode = %d, want 403", apiErr.StatusCode)
	}
	if apiErr.Code != "approval_requires_human" {
		t.Errorf("Code = %q, want approval_requires_human", apiErr.Code)
	}
	if !strings.Contains(apiErr.Message, "person's decision") {
		t.Errorf("Message = %q, want the server's human message, not the raw envelope", apiErr.Message)
	}
	if strings.Contains(apiErr.Message, "map[") || strings.Contains(apiErr.Message, "code=") {
		t.Errorf("Message = %q, looks like a rendered map", apiErr.Message)
	}
	if !errors.Is(err, ErrForbidden) {
		t.Errorf("errors.Is(err, ErrForbidden) = false; status fallback should map 403")
	}
	if requests != 1 {
		t.Errorf("requests = %d, want 1 (403 must not be retried)", requests)
	}
	if method != http.MethodPost || path != "/api/v1/coder/missions/m-9/approve" {
		t.Errorf("request = %s %s, want POST /api/v1/coder/missions/m-9/approve", method, path)
	}
	if !body["approve"] {
		t.Errorf("approval body = %v, want approve=true", body)
	}
}
