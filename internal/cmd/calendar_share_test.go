package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"google.golang.org/api/calendar/v3"
)

func TestExecuteCalendarShareJSON(t *testing.T) {
	var got calendar.AclRule
	calls := 0
	svc, closeSvc := newCalendarServiceForTest(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.EscapedPath(), "/calendar/v3")
		if r.Method != http.MethodPost || path != "/calendars/team%40example.com/acl" {
			http.NotFound(w, r)
			return
		}
		calls++
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":    "user:reader@example.com",
			"role":  got.Role,
			"scope": got.Scope,
		})
	}))
	defer closeSvc()

	result := executeWithCalendarTestService(t, []string{
		"--json", "--account", "a@b.com", "calendar", "share",
		"team@example.com", "reader@example.com", "--role", "reader",
	}, svc)
	if result.err != nil {
		t.Fatalf("execute: %v", result.err)
	}
	if calls != 1 {
		t.Fatalf("insert calls = %d, want 1", calls)
	}
	if got.Role != "reader" || got.Scope == nil || got.Scope.Type != "user" || got.Scope.Value != "reader@example.com" {
		t.Fatalf("unexpected ACL request: %#v", got)
	}

	var payload struct {
		Rule calendar.AclRule `json:"rule"`
	}
	if err := json.Unmarshal([]byte(result.stdout), &payload); err != nil {
		t.Fatalf("decode output: %v\nout=%q", err, result.stdout)
	}
	if payload.Rule.Id != "user:reader@example.com" || payload.Rule.Role != "reader" {
		t.Fatalf("unexpected output: %#v", payload.Rule)
	}
}

func TestCalendarShareDryRunSkipsService(t *testing.T) {
	result := executeWithCalendarTestServiceFactory(t, []string{
		"--json", "--dry-run", "--account", "a@b.com", "calendar", "share",
		"team@example.com", "writer@example.com", "--role", "writer",
	}, func(context.Context, string) (*calendar.Service, error) {
		t.Fatal("calendar service opened during dry-run")
		return nil, errors.New("unexpected calendar service call")
	})
	if result.err != nil {
		t.Fatalf("dry-run error = %v, want success", result.err)
	}

	var payload struct {
		DryRun  bool   `json:"dry_run"`
		Op      string `json:"op"`
		Request struct {
			CalendarID string           `json:"calendar_id"`
			Rule       calendar.AclRule `json:"rule"`
		} `json:"request"`
	}
	if err := json.Unmarshal([]byte(result.stdout), &payload); err != nil {
		t.Fatalf("decode dry-run: %v\nout=%q", err, result.stdout)
	}
	if !payload.DryRun || payload.Op != "calendar.share" || payload.Request.CalendarID != "team@example.com" {
		t.Fatalf("unexpected dry-run output: %#v", payload)
	}
	if payload.Request.Rule.Role != "writer" || payload.Request.Rule.Scope == nil || payload.Request.Rule.Scope.Value != "writer@example.com" {
		t.Fatalf("unexpected dry-run rule: %#v", payload.Request.Rule)
	}
}

func TestCalendarShareRejectsUnsupportedRole(t *testing.T) {
	result := executeWithCalendarTestServiceFactory(t, []string{
		"--account", "a@b.com", "calendar", "share",
		"team@example.com", "reader@example.com", "--role", "owner",
	}, func(context.Context, string) (*calendar.Service, error) {
		t.Fatal("calendar service opened for invalid role")
		return nil, errors.New("unexpected calendar service call")
	})
	if result.err == nil || ExitCode(result.err) != 2 || !strings.Contains(result.err.Error(), "--role must be one of") {
		t.Fatalf("error = %v, want role usage error", result.err)
	}
}
