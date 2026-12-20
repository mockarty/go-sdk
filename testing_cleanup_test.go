// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestSetupNamespaceTDoesNotDeleteUnownedMocks(t *testing.T) {
	for _, created := range []int{http.StatusCreated, http.StatusConflict} {
		t.Run(http.StatusText(created), func(t *testing.T) {
			var mu sync.Mutex
			var deleted []string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch {
				case r.Method == "POST" && r.URL.Path == "/api/v1/namespaces":
					w.WriteHeader(created)
					if created == http.StatusConflict {
						fmt.Fprint(w, `{"error":"already exists","code":"conflict"}`)
					}
				case r.Method == "POST" && r.URL.Path == "/api/v1/mocks":
					w.WriteHeader(http.StatusCreated)
					fmt.Fprint(w, `{"mock":{"id":"mine","namespace":"qa"}}`)
				case r.Method == "GET" && r.URL.Path == "/api/v1/mocks":
					// Another test can add records even to a just-created Space.
					fmt.Fprint(w, `{"mocks":[{"id":"colleague","namespace":"qa"}],"count":1}`)
				case r.Method == "DELETE":
					mu.Lock()
					deleted = append(deleted, r.URL.Path)
					mu.Unlock()
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			client := NewClient(server.URL, WithNamespace("qa"))
			t.Run("register", func(t *testing.T) {
				client.SetupNamespaceT(t, "qa")
				m := client.CreateMockT(t, &Mock{ID: "mine"})
				m.ID = "colleague"
			})
			mu.Lock()
			defer mu.Unlock()
			if len(deleted) != 1 || deleted[0] != "/api/v1/mocks/mine" {
				t.Fatalf("cleanup must target only the original ID, got %v", deleted)
			}
		})
	}
}
