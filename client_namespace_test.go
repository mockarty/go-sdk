// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_NamespaceHeaderDefault(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Mockarty-Namespace")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	if err := c.do(context.Background(), "GET", "/test", nil, nil); err != nil {
		t.Fatalf("do: %v", err)
	}
	if got != "sandbox" {
		t.Errorf("X-Mockarty-Namespace = %q, want %q", got, "sandbox")
	}
}

func TestClient_NamespaceHeaderFromWithNamespace(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Mockarty-Namespace")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, WithNamespace("sdk-df-team"))
	if err := c.do(context.Background(), "GET", "/test", nil, nil); err != nil {
		t.Fatalf("do: %v", err)
	}
	if got != "sdk-df-team" {
		t.Errorf("X-Mockarty-Namespace = %q, want %q", got, "sdk-df-team")
	}
}

func TestClient_NamespaceHeaderEmptyNamespaceOmitted(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Mockarty-Namespace")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, WithNamespace(""))
	if err := c.do(context.Background(), "GET", "/test", nil, nil); err != nil {
		t.Fatalf("do: %v", err)
	}
	if got != "" {
		t.Errorf("X-Mockarty-Namespace = %q, want empty", got)
	}
}

func TestClient_NamespaceHeaderContextOverrideNotClobbered(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Mockarty-Namespace")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, WithNamespace("client-ns"))
	ctx := withRequestHeaders(context.Background(), map[string]string{"X-Mockarty-Namespace": "ctx-ns"})
	if err := c.do(ctx, "GET", "/test", nil, nil); err != nil {
		t.Fatalf("do: %v", err)
	}
	if got != "ctx-ns" {
		t.Errorf("X-Mockarty-Namespace = %q, want %q", got, "ctx-ns")
	}
}

func TestCollection_CreateRequestNamespaceMatchesBody(t *testing.T) {
	var (
		gotHeader string
		gotBody   Collection
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Mockarty-Namespace")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"col-1","namespace":"body-ns","name":"demo"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, WithNamespace("client-ns"))
	created, err := c.Collections().Create(context.Background(), &Collection{
		Namespace:      "body-ns",
		Name:           "demo",
		Protocol:       "http",
		CollectionType: "personal",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created == nil || created.ID != "col-1" {
		t.Fatalf("Create returned %+v", created)
	}
	if gotBody.Namespace != "body-ns" {
		t.Errorf("body namespace = %q, want %q", gotBody.Namespace, "body-ns")
	}
	if gotHeader != "body-ns" {
		t.Errorf("X-Mockarty-Namespace = %q, want %q", gotHeader, "body-ns")
	}
}

func TestCollection_CreateDefaultsNamespaceFromClient(t *testing.T) {
	var (
		gotHeader string
		gotBody   Collection
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Mockarty-Namespace")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"col-2","namespace":"client-ns"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, WithNamespace("client-ns"))
	if _, err := c.Collections().Create(context.Background(), &Collection{Name: "demo"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if gotBody.Namespace != "client-ns" {
		t.Errorf("body namespace = %q, want %q", gotBody.Namespace, "client-ns")
	}
	if gotHeader != "client-ns" {
		t.Errorf("X-Mockarty-Namespace = %q, want %q", gotHeader, "client-ns")
	}
}

func TestCollection_UpdateRequestNamespaceMatchesBody(t *testing.T) {
	var (
		gotHeader string
		gotBody   Collection
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Mockarty-Namespace")
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"col-1"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, WithNamespace("client-ns"))
	if _, err := c.Collections().Update(context.Background(), "col-1", &Collection{
		Namespace:   "body-ns",
		Name:        "renamed",
		Description: "updated",
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if gotBody.Namespace != "body-ns" {
		t.Errorf("body namespace = %q, want %q", gotBody.Namespace, "body-ns")
	}
	if gotHeader != "body-ns" {
		t.Errorf("X-Mockarty-Namespace = %q, want %q", gotHeader, "body-ns")
	}
}

func TestTestPlans_CreateSendsNamespaceHeader(t *testing.T) {
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Mockarty-Namespace")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"p1","namespace":"team-a","name":"smoke"}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, WithNamespace("team-a"))
	if _, err := c.TestPlans().Create(context.Background(), TestPlan{Name: "smoke"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if gotHeader != "team-a" {
		t.Errorf("X-Mockarty-Namespace = %q, want %q", gotHeader, "team-a")
	}
}
