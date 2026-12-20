// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"errors"
	"testing"
)

// CreateMockT creates a mock and registers a cleanup function that deletes
// it when the test completes. This is the recommended way to create mocks
// in tests.
func (c *Client) CreateMockT(t *testing.T, mock *Mock) *Mock {
	t.Helper()

	resp, err := c.Mocks().Create(context.Background(), mock)
	if err != nil {
		t.Fatalf("mockarty: create mock: %v", err)
	}

	// Snapshot the returned ID. Callers may edit the mock for their next
	// request; that must never redirect cleanup to someone else's record.
	id := resp.Mock.ID
	if id == "" || (mock.ID != "" && id != mock.ID) {
		t.Fatalf("mockarty: create mock: server did not confirm the requested mock ID")
	}
	t.Cleanup(func() {
		if err := c.Mocks().Delete(context.Background(), id); err != nil && !errors.Is(err, ErrNotFound) {
			t.Errorf("mockarty: delete test mock: %v", err)
		}
	})

	return &resp.Mock
}

// SetupNamespaceT requests the namespace, accepting a conflict when it
// already exists. It never deletes mocks: even a new namespace can be shared
// by concurrent tests. CreateMockT and MustCreateMock register cleanup for
// their individual mocks. Give each test a unique mock ID.
func (c *Client) SetupNamespaceT(t *testing.T, namespace string) {
	t.Helper()
	if err := c.Namespaces().Create(t.Context(), namespace); err != nil && !errors.Is(err, ErrConflict) {
		t.Fatalf("mockarty: create namespace: %v", err)
	}
}

// MustCreateMock is a convenience that creates a mock from a builder,
// registers cleanup, and returns the created mock. Fails the test on error.
func (c *Client) MustCreateMock(t *testing.T, builder *MockBuilder) *Mock {
	t.Helper()
	return c.CreateMockT(t, builder.Build())
}

// RunPlanT triggers a Test Plan run, blocks until it reaches a terminal
// state (or the test deadline trips), and fails the test on a non-success
// outcome. The plan run id is returned so the caller can attach it as a
// metadata reference (e.g. as a CI artifact link).
//
// This is the process-level glue point: a single line in a Go test boots
// a Mockarty plan, waits, and surfaces the verdict. Use it when your test
// is the orchestrator and the plan run is its work unit.
//
// The method intentionally does NOT mutate the plan or its items — write
// access to plan content is a separate, deliberate operation. If the
// caller needs cancellation, pass a ctx with a timeout into the
// underlying TestPlansAPI directly; this helper uses ctx.Background and
// the test deadline.
func (c *Client) RunPlanT(t *testing.T, planID string) (runID string) {
	t.Helper()
	ctx := context.Background()
	run, err := c.TestPlans().Run(ctx, planID, RunOptions{})
	if err != nil {
		t.Fatalf("mockarty: trigger plan run for %q: %v", planID, err)
	}
	if run == nil || run.ID == "" {
		t.Fatalf("mockarty: trigger plan run for %q returned no run id", planID)
	}
	final, err := c.TestPlans().WaitForRun(ctx, run.ID, 0)
	if err != nil {
		t.Fatalf("mockarty: wait plan run %q: %v", run.ID, err)
	}
	switch final.Status {
	case "succeeded", "completed", "passed":
		if final.FailedItems > 0 {
			t.Fatalf("mockarty: plan run %s ended %s but %d items failed",
				final.ID, final.Status, final.FailedItems)
		}
	default:
		t.Fatalf("mockarty: plan run %s ended in %s (%d/%d failed)",
			final.ID, final.Status, final.FailedItems, final.TotalItems)
	}
	return run.ID
}
