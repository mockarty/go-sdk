// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestBatchChecksTheSavedMocks(t *testing.T) {
	for _, tc := range []struct {
		name, reply string
		ok          bool
	}{
		{"complete", `{"success":true,"created":2,"createdIds":["b","a"]}`, true},
		{"legacyCount", `{"created":2}`, true},
		{"partial", `{"success":true,"created":1,"createdIds":["a"],"skipped":1}`, false},
		{"wrong", `{"created":2,"createdIds":["a","a"]}`, false},
		{"errors", `{"created":2,"errors":["not saved"]}`, false},
		{"missing", `{}`, false},
		{"truncated", `{"created":`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, client := newTestServer(t, map[string]http.HandlerFunc{"POST /api/v1/mocks/batch": func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, tc.reply) }})
			mocks := []*Mock{{ID: "a"}, {ID: "b"}}
			err := client.Mocks().BatchCreate(context.Background(), mocks)
			if (err == nil) != tc.ok {
				t.Fatalf("batch error=%v", err)
			}
		})
	}
}
func TestBatchDoesNotRetryAfterAnUncertainWrite(t *testing.T) {
	var attempts atomic.Int32
	srv, _ := newTestServer(t, map[string]http.HandlerFunc{"POST /api/v1/mocks/batch": func(w http.ResponseWriter, _ *http.Request) { attempts.Add(1); w.WriteHeader(503) }})
	c := NewClient(srv.URL, WithRetry(2, 1))
	err := c.Mocks().BatchCreate(context.Background(), []*Mock{{ID: "one"}})
	if err == nil || attempts.Load() != 1 {
		t.Fatalf("got %d attempts, error=%v", attempts.Load(), err)
	}
}
