package cmd

import (
	"context"
	"fmt"
	"strings"

	"google.golang.org/api/calendar/v3"

	"github.com/steipete/gogcli/internal/outfmt"
	"github.com/steipete/gogcli/internal/ui"
)

type CalendarShareCmd struct {
	CalendarID string `arg:"" name:"calendarId" help:"Owned calendar ID or alias"`
	Email      string `arg:"" name:"email" help:"User email address"`
	Role       string `name:"role" help:"Access role" default:"reader" enum:"reader,writer"`
}

func (c *CalendarShareCmd) Run(ctx context.Context, flags *RootFlags) error {
	u := ui.FromContext(ctx)
	calendarID := strings.TrimSpace(c.CalendarID)
	if calendarID == "" {
		return usage("calendarId required")
	}
	email := strings.TrimSpace(c.Email)
	if email == "" {
		return usage("email required")
	}

	rule := &calendar.AclRule{
		Role: c.Role,
		Scope: &calendar.AclRuleScope{
			Type:  "user",
			Value: email,
		},
	}
	if dryRunErr := dryRunExit(ctx, flags, "calendar.share", map[string]any{
		"calendar_id": calendarID,
		"rule":        rule,
	}); dryRunErr != nil {
		return dryRunErr
	}

	account, err := requireAccount(flags)
	if err != nil {
		return err
	}
	svc, err := calendarService(ctx, account)
	if err != nil {
		return err
	}
	store, err := commandConfigStore(ctx)
	if err != nil {
		return err
	}
	calendarID, err = resolveCalendarSelector(ctx, store, svc, calendarID, false)
	if err != nil {
		return err
	}

	created, err := svc.Acl.Insert(calendarID, rule).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("share calendar: %w", err)
	}
	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(ctx, stdoutWriter(ctx), map[string]any{"rule": created})
	}

	u.Out().Linef("id\t%s", created.Id)
	u.Out().Linef("scope_type\t%s", created.Scope.Type)
	u.Out().Linef("scope_value\t%s", created.Scope.Value)
	u.Out().Linef("role\t%s", created.Role)
	return nil
}
