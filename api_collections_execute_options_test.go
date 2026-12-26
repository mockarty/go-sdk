// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

type capturedCollectionRequest struct {
	method      string
	path        string
	contentType string
	body        string
}

func captureCollectionRequests(t *testing.T, hits *int32) (*httptest.Server, *capturedCollectionRequest) {
	t.Helper()
	captured := &capturedCollectionRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			atomic.AddInt32(hits, 1)
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		captured.method = r.Method
		captured.path = r.URL.Path
		captured.contentType = r.Header.Get("Content-Type")
		captured.body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"passed","totalTests":1,"passedTests":1}`))
	}))
	t.Cleanup(srv.Close)
	return srv, captured
}

func TestCollectionExecuteWithoutOptionSendsNoBody(t *testing.T) {
	srv, captured := captureCollectionRequests(t, nil)

	result, err := NewClient(srv.URL).Collections().Execute(context.Background(), "collection-id")
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.Status != "passed" || result.PassedTests != 1 {
		t.Fatalf("result wrong: %+v", result)
	}
	if captured.method != http.MethodPost || captured.path != "/api/v1/api-tester/collections/collection-id/execute" {
		t.Fatalf("wrong request: %s %s", captured.method, captured.path)
	}
	if captured.body != "" {
		t.Fatalf("default execute must stay body-less, got %q", captured.body)
	}
	if captured.contentType != "" {
		t.Fatalf("default execute must not set Content-Type, got %q", captured.contentType)
	}
}

func TestCollectionExecuteRunAgainstMocksSendsJSONBody(t *testing.T) {
	srv, captured := captureCollectionRequests(t, nil)

	if _, err := NewClient(srv.URL).Collections().Execute(context.Background(), "collection-id", WithRunAgainst(RunAgainstMocks)); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if captured.method != http.MethodPost || captured.path != "/api/v1/api-tester/collections/collection-id/execute" {
		t.Fatalf("wrong request: %s %s", captured.method, captured.path)
	}
	if captured.body != `{"runAgainst":"mocks"}` {
		t.Fatalf("body = %q, want %q", captured.body, `{"runAgainst":"mocks"}`)
	}
	if captured.contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", captured.contentType)
	}
}

func TestCollectionExecuteMultipleWithoutOptionBodyUnchanged(t *testing.T) {
	srv, captured := captureCollectionRequests(t, nil)

	if _, err := NewClient(srv.URL).Collections().ExecuteMultiple(context.Background(), []string{"a", "b"}); err != nil {
		t.Fatalf("ExecuteMultiple: %v", err)
	}
	if captured.method != http.MethodPost || captured.path != "/api/v1/api-tester/collections/execute-multiple" {
		t.Fatalf("wrong request: %s %s", captured.method, captured.path)
	}
	if captured.body != `{"collectionIds":["a","b"]}` {
		t.Fatalf("body = %q, want %q", captured.body, `{"collectionIds":["a","b"]}`)
	}
}

func TestCollectionExecuteMultipleRunAgainstMocksAddsField(t *testing.T) {
	srv, captured := captureCollectionRequests(t, nil)

	if _, err := NewClient(srv.URL).Collections().ExecuteMultiple(context.Background(), []string{"a", "b"}, WithRunAgainst(RunAgainstMocks)); err != nil {
		t.Fatalf("ExecuteMultiple: %v", err)
	}
	if captured.method != http.MethodPost || captured.path != "/api/v1/api-tester/collections/execute-multiple" {
		t.Fatalf("wrong request: %s %s", captured.method, captured.path)
	}
	if captured.body != `{"collectionIds":["a","b"],"runAgainst":"mocks"}` {
		t.Fatalf("body = %q, want %q", captured.body, `{"collectionIds":["a","b"],"runAgainst":"mocks"}`)
	}
	if captured.contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", captured.contentType)
	}
}

func TestCollectionExecuteRejectsUnsupportedRunAgainst(t *testing.T) {
	var hits int32
	srv, _ := captureCollectionRequests(t, &hits)
	client := NewClient(srv.URL)

	for _, value := range []string{"", "Mocks", " mocks", "mocks ", "mocks\n", "target", "mock", "production"} {
		t.Run(value, func(t *testing.T) {
			if _, err := client.Collections().Execute(context.Background(), "collection-id", WithRunAgainst(value)); err == nil {
				t.Fatalf("Execute accepted runAgainst %q", value)
			}
			if _, err := client.Collections().ExecuteMultiple(context.Background(), []string{"a"}, WithRunAgainst(value)); err == nil {
				t.Fatalf("ExecuteMultiple accepted runAgainst %q", value)
			}
		})
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("unsupported runAgainst reached the server %d times", got)
	}
}

func TestCollectionExecuteNilOptionTolerated(t *testing.T) {
	srv, captured := captureCollectionRequests(t, nil)
	client := NewClient(srv.URL)

	if _, err := client.Collections().Execute(context.Background(), "collection-id", nil); err != nil {
		t.Fatalf("Execute with nil option: %v", err)
	}
	if captured.body != "" {
		t.Fatalf("nil option must behave like absent option, got body %q", captured.body)
	}
	if _, err := client.Collections().ExecuteMultiple(context.Background(), []string{"a"}, nil); err != nil {
		t.Fatalf("ExecuteMultiple with nil option: %v", err)
	}
	if captured.body != `{"collectionIds":["a"]}` {
		t.Fatalf("ExecuteMultiple with nil option body = %q", captured.body)
	}
}
