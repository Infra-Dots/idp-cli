package org

import (
	"testing"

	"github.com/infradots/idp-cli/internal/api"
)

func TestAuditFilter(t *testing.T) {
	for _, tc := range []struct {
		date            string
		limit           int
		want            api.AuditFilter
		wantErrContains string
	}{
		{date: "", want: api.AuditFilter{}},
		{date: "2026", want: api.AuditFilter{Year: "2026"}},
		{date: "2026-12", want: api.AuditFilter{Year: "2026", Month: "12"}},
		{date: "2026-12-16", want: api.AuditFilter{Year: "2026", Month: "12", Day: "16"}},
		// Single-digit input must reach the API zero-padded: the S3 key is 2026/01/02,
		// so "2026-1-2" as given would list a prefix that does not exist.
		{date: "2026-1-2", want: api.AuditFilter{Year: "2026", Month: "01", Day: "02"}},
		{date: "", limit: 50, want: api.AuditFilter{Limit: 50}},
		{date: "16-12-2026", wantErrContains: "want 2006"},
		{date: "2026-13-01", wantErrContains: "want 2006"},
		{date: "yesterday", wantErrContains: "want 2006"},
		{date: "2026-12-16-01", wantErrContains: "want 2006"},
		{limit: -1, wantErrContains: "must be positive"},
	} {
		got, err := auditFilter(tc.date, tc.limit)
		if tc.wantErrContains != "" {
			if err == nil {
				t.Errorf("auditFilter(%q, %d): want an error", tc.date, tc.limit)
			} else if !contains(err.Error(), tc.wantErrContains) {
				t.Errorf("auditFilter(%q, %d): error %q, want it to mention %q", tc.date, tc.limit, err, tc.wantErrContains)
			}
			continue
		}
		if err != nil {
			t.Errorf("auditFilter(%q, %d): %v", tc.date, tc.limit, err)
			continue
		}
		if got != tc.want {
			t.Errorf("auditFilter(%q, %d) = %+v, want %+v", tc.date, tc.limit, got, tc.want)
		}
	}
}

func TestAuditFilterQuery(t *testing.T) {
	for _, tc := range []struct {
		filter api.AuditFilter
		want   string
	}{
		{api.AuditFilter{}, ""},
		{api.AuditFilter{Year: "2026"}, "?year=2026"},
		{api.AuditFilter{Limit: 50}, "?limit=50"},
		{api.AuditFilter{Year: "2026", Month: "12", Day: "16", Limit: 5}, "?day=16&limit=5&month=12&year=2026"},
	} {
		if got := tc.filter.Query(); got != tc.want {
			t.Errorf("%+v.Query() = %q, want %q", tc.filter, got, tc.want)
		}
	}
}

func TestAuditRow(t *testing.T) {
	row := auditRow(api.AuditEntry{
		Timestamp:  "2026-12-16T10:04:12Z",
		Method:     "DELETE",
		Path:       "/api/organizations/acme/workspaces/payments/",
		User:       api.AuditActor{Name: "ada@example.com", Type: "User"},
		Resource:   api.AuditResource{Name: "payments", Type: "Workspace"},
		StatusCode: 204,
	})
	// The timestamp renders in local time, so assert on the rest.
	if row[1] != "ada@example.com" {
		t.Errorf("who = %q, want the bare email for a User", row[1])
	}
	if row[2] != "DELETE" || row[4] != "payments" || row[5] != "204" {
		t.Errorf("row = %v", row)
	}

	worker := auditRow(api.AuditEntry{
		User:     api.AuditActor{Name: "idp-executor-68f7774b65-rp5pn", Type: "Worker"},
		Resource: api.AuditResource{Type: "state-versions"},
	})
	if worker[1] != "idp-executor-68f7774b65-rp5pn (Worker)" {
		t.Errorf("who = %q, want the type alongside a non-human actor", worker[1])
	}
	// Falls back through name -> type -> id -> "-", so an unnamed resource still says what it was.
	if worker[4] != "state-versions" {
		t.Errorf("resource = %q", worker[4])
	}
	if worker[5] != "-" {
		t.Errorf("result = %q, want - when the event carried no status", worker[5])
	}
}

func contains(haystack, needle string) bool {
	return len(haystack) >= len(needle) && (haystack == needle || len(needle) == 0 ||
		indexOf(haystack, needle) >= 0)
}

func indexOf(haystack, needle string) int {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
