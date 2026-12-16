package org

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/infradots/idp-cli/internal/api"
	"github.com/infradots/idp-cli/internal/cli"
)

var auditHeaders = []string{"WHEN", "WHO", "METHOD", "PATH", "RESOURCE", "RESULT"}

func newAuditCmd() *cobra.Command {
	var date string
	var limit int

	cmd := &cobra.Command{
		Use:   "audit",
		Short: "Show the organization's audit trail",
		Long: `Show what people and tokens changed in the organization, newest first.

Only changes are recorded - POST, PUT, PATCH and DELETE - and only those that
succeeded, so a refused change leaves no entry. Entries are kept for 30 days.
Reading the trail needs the organization write permission.

The table leaves out the request body; use -f json to see it.`,
		Example: `  idp org audit --org my-org
  idp org audit --org my-org --date 2026-12-16
  idp org audit --org my-org --date 2026-12 --limit 50
  idp org audit --org my-org -f json | jq '.[] | select(.method == "DELETE")'`,
		RunE: func(cmd *cobra.Command, args []string) error {
			scope, err := cli.NewOrgScope()
			if err != nil {
				return err
			}

			filter, err := auditFilter(date, limit)
			if err != nil {
				return err
			}

			entries, err := scope.Client.GetAuditLogs(scope.Org, filter)
			if err != nil {
				return err
			}

			if scope.Printer.Quiet {
				for _, e := range entries {
					scope.Printer.PrintID(e.Timestamp)
				}
				return nil
			}

			rows := make([][]string, len(entries))
			for i, e := range entries {
				rows[i] = auditRow(e)
			}
			return scope.Printer.Print(entries, auditHeaders, rows)
		},
	}

	f := cmd.Flags()
	f.StringVar(&date, "date", "", "Narrow to a day (2026-12-16), a month (2026-12) or a year (2026)")
	f.IntVar(&limit, "limit", 0, "Newest N entries (default: the API's 1000)")
	return cmd
}

// auditFilter splits --date into the year/month/day the API takes separately. The API
// ignores month without year and day without month, so a partial date narrows from the
// left and nothing else is accepted.
func auditFilter(date string, limit int) (api.AuditFilter, error) {
	filter := api.AuditFilter{Limit: limit}
	if limit < 0 {
		return filter, fmt.Errorf("--limit must be positive")
	}
	if date == "" {
		return filter, nil
	}

	// Non-padded layouts, which Go also accepts padded input for. Format below always pads,
	// because the S3 key is 2026/01/02 -- "2026-1-2" passed through would list nothing.
	layouts := map[int]string{1: "2006", 2: "2006-1", 3: "2006-1-2"}
	parts := strings.Split(date, "-")
	layout, ok := layouts[len(parts)]
	if !ok {
		return filter, fmt.Errorf("--date %q: want 2006, 2006-01 or 2006-01-02", date)
	}
	parsed, err := time.Parse(layout, date)
	if err != nil {
		return filter, fmt.Errorf("--date %q: want 2006, 2006-01 or 2006-01-02", date)
	}

	filter.Year = parsed.Format("2006")
	if len(parts) > 1 {
		filter.Month = parsed.Format("01")
	}
	if len(parts) > 2 {
		filter.Day = parsed.Format("02")
	}
	return filter, nil
}

func auditRow(e api.AuditEntry) []string {
	when := e.Timestamp
	if parsed, err := time.Parse(time.RFC3339, e.Timestamp); err == nil {
		when = parsed.Local().Format("2006-01-02 15:04:05")
	}

	who := e.User.Name
	if who == "" {
		who = "unknown"
	}
	// Worker, OrganizationTeam and InternalServiceAccount names say nothing about what
	// they are; a person's name or email does.
	if e.User.Type != "" && e.User.Type != "User" {
		who = fmt.Sprintf("%s (%s)", who, e.User.Type)
	}

	result := "-"
	if e.StatusCode != 0 {
		result = fmt.Sprintf("%d", e.StatusCode)
	}
	return []string{when, who, e.Method, e.Path, firstNonEmpty(e.Resource.Name, e.Resource.Type, e.Resource.ID, "-"), result}
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
