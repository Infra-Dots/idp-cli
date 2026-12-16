package api

import (
	"fmt"
	"net/url"
	"strconv"
)

// Organization represents an InfraDots organization. Its configuration is
// nested under settings, mirroring OrganizationSerializer.
type Organization struct {
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	Settings     OrganizationSettings `json:"settings"`
	IsTrial      bool                 `json:"is_trial"`
	TrialEnddate string               `json:"trial_enddate"`
	CreatedAt    string               `json:"created_at"`
	UpdatedAt    string               `json:"updated_at"`
}

// OrganizationSettings is the organization's configuration object.
type OrganizationSettings struct {
	ExecutionMode         string `json:"execution_mode"`
	AgentsEnabled         bool   `json:"agents_enabled"`
	DriftDetectionEnabled bool   `json:"drift_detection_enabled"`
}

// UserToken represents a personal API token.
//
// Token carries the signed JWT, which the API returns only in the response to
// creation. It is never retrievable afterwards, so `token create` has to print it.
type UserToken struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	Token       string `json:"token,omitempty"`
	Created     string `json:"created"`
	LastUsed    string `json:"last_used,omitempty"`
	Expiration  string `json:"expiration,omitempty"`
}

// CreateTokenInput holds the fields for minting a token. ExpirationDays of 0
// means the API's default (3650 days).
type CreateTokenInput struct {
	Description string `json:"description"`
	Expiration  int    `json:"expiration,omitempty"`
}

// ListOrganizations returns all organizations the authenticated user belongs to.
func (c *Client) ListOrganizations() ([]Organization, error) {
	return getList[Organization](c, "/api/organizations/")
}

// GetOrganization returns a single organization by name.
func (c *Client) GetOrganization(name string) (*Organization, error) {
	var org Organization
	if err := c.Get(fmt.Sprintf("/api/organizations/%s/", name), &org); err != nil {
		return nil, err
	}
	return &org, nil
}

// ListTokens returns the current user's API tokens.
func (c *Client) ListTokens() ([]UserToken, error) {
	return getList[UserToken](c, "/api/users/tokens/")
}

// CreateToken mints a new personal API token. The returned UserToken carries
// the only copy of the secret the caller will ever see.
func (c *Client) CreateToken(in CreateTokenInput) (*UserToken, error) {
	var token UserToken
	if err := c.Post("/api/users/tokens/", in, &token); err != nil {
		return nil, err
	}
	return &token, nil
}

// RevokeToken deletes an API token by ID.
func (c *Client) RevokeToken(tokenID string) error {
	return c.Delete(fmt.Sprintf("/api/users/tokens/%s/", tokenID))
}

// AuditEntry is one audit-trail event, as the organization audit endpoint returns it.
// It mirrors what AuditMiddleware publishes: no serializer defines this shape, so the
// fields are optional and a missing one means the writer had nothing to put there.
type AuditEntry struct {
	Timestamp    string         `json:"timestamp"`
	Method       string         `json:"method"`
	Path         string         `json:"path"`
	User         AuditActor     `json:"user"`
	Resource     AuditResource  `json:"resource"`
	StatusCode   int            `json:"status_code"`
	Organization string         `json:"organization,omitempty"`
	Workspace    string         `json:"workspace,omitempty"`
	RequestData  map[string]any `json:"request_data,omitempty"`
}

// AuditActor is who made the change: a user, a team token, a worker or a service account.
type AuditActor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// AuditResource is what the request returned, when the response named one.
type AuditResource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// AuditFilter narrows the trail. The API ignores Month without Year and Day without
// Month, so Day alone is not a filter; Limit 0 leaves the API's default of 1000.
type AuditFilter struct {
	Year  string
	Month string
	Day   string
	Limit int
}

// Query renders the filter as the URL query the audit endpoint takes.
func (f AuditFilter) Query() string {
	values := url.Values{}
	for key, value := range map[string]string{"year": f.Year, "month": f.Month, "day": f.Day} {
		if value != "" {
			values.Set(key, value)
		}
	}
	if f.Limit > 0 {
		values.Set("limit", strconv.Itoa(f.Limit))
	}
	if len(values) == 0 {
		return ""
	}
	return "?" + values.Encode()
}

// GetAuditLogs returns an organization's audit trail, newest first.
// Reading it needs the organization write permission, so a plain member gets 403.
func (c *Client) GetAuditLogs(orgName string, filter AuditFilter) ([]AuditEntry, error) {
	var body struct {
		Logs  []AuditEntry `json:"logs"`
		Count int          `json:"count"`
	}
	path := fmt.Sprintf("/api/organizations/%s/audit/%s", orgName, filter.Query())
	if err := c.Get(path, &body); err != nil {
		return nil, err
	}
	return body.Logs, nil
}
