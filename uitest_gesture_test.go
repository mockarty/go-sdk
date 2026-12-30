// Copyright (c) 2026 Mockarty. All rights reserved.
// SPDX-License-Identifier: MIT

package mockarty

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestUITestGesturePayload(t *testing.T) {
	mobile := NewUITest("swipe").Platform("android").AppID("org.example.app").
		Swipe(0, 1600, 480, 0, 325).Scroll("down").SwipeDirection("right").Press("", "Back")
	var body struct {
		Platform string           `json:"platform"`
		AppID    string           `json:"appId"`
		Actions  []map[string]any `json:"actions"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		_, _ = w.Write([]byte(`{"id":"t1"}`))
	}))
	defer server.Close()
	if _, err := NewClient(server.URL, WithAPIKey("test")).UITests().Create(context.Background(), mobile); err != nil {
		t.Fatal(err)
	}
	if body.Platform != "android" || body.AppID != "org.example.app" || len(body.Actions) != 4 {
		t.Fatalf("invalid mobile test: %+v", body)
	}
	want := map[string]any{"x1": 0.0, "y1": 1600.0, "x2": 480.0, "y2": 0.0, "durationMs": 325.0}
	if !reflect.DeepEqual(body.Actions[0]["extras"], want) || body.Actions[0]["type"] != "swipe" {
		t.Fatal(body.Actions[0])
	}
	if !reflect.DeepEqual(body.Actions[1]["extras"], map[string]any{"direction": "down"}) || !reflect.DeepEqual(body.Actions[2]["extras"], map[string]any{"direction": "right"}) || body.Actions[3]["key"] != "Back" {
		t.Fatal(body.Actions)
	}
	web, err := NewUITest("web").Navigate("https://example.test").ScrollTo(0, 125.75).DragAndDrop("#a", "#b").ToJSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(web, &body); err != nil {
		t.Fatal(err)
	}
	if body.Platform != "web" || body.Actions[0]["url"] != "https://example.test" || !reflect.DeepEqual(body.Actions[1]["extras"], map[string]any{"x": 0.0, "y": 125.75}) || !reflect.DeepEqual(body.Actions[2]["extras"], map[string]any{"targetSelector": "#b"}) {
		t.Fatal(string(web))
	}
}
