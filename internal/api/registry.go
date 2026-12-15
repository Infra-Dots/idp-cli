package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// RegistryModule is one private module in an organization's registry. "Latest" is the highest
// published version -- what a `~>` constraint resolves to -- and LatestPublishedAt is when that
// version was published, not when the module was last touched.
type RegistryModule struct {
	Name              string `json:"name"`
	Provider          string `json:"provider"`
	VersionCount      int    `json:"version_count"`
	LatestVersion     string `json:"latest_version"`
	LatestPublishedAt string `json:"latest_published_at"`
}

// RegistryModuleVersion is one published version. SHA256 and SizeBytes are of the plaintext tarball,
// before the registry encrypts it under the organization's data key.
type RegistryModuleVersion struct {
	Version     string `json:"version"`
	SHA256      string `json:"sha256"`
	SizeBytes   int64  `json:"size_bytes"`
	PublishedBy string `json:"published_by"`
	PublishedAt string `json:"published_at"`
}

func (c *Client) ListRegistryModules(orgName string) ([]RegistryModule, error) {
	return getList[RegistryModule](c, fmt.Sprintf("/api/organizations/%s/registry/modules/",
		url.PathEscape(orgName)))
}

func (c *Client) ListModuleVersions(orgName, name, provider string) ([]RegistryModuleVersion, error) {
	return getList[RegistryModuleVersion](c, fmt.Sprintf(
		"/api/organizations/%s/registry/modules/%s/%s/versions/",
		url.PathEscape(orgName), url.PathEscape(name), url.PathEscape(provider)))
}

// DeleteModuleVersion unpublishes a version. It drops the metadata only: the encrypted object stays
// in the bucket, unreachable once the version no longer lists but still occupying space.
func (c *Client) DeleteModuleVersion(orgName, name, provider, version string) error {
	return c.Delete(fmt.Sprintf("/api/organizations/%s/registry/modules/%s/%s/versions/%s/",
		url.PathEscape(orgName), url.PathEscape(name), url.PathEscape(provider),
		url.PathEscape(version)))
}

// PublishModule uploads a module tarball to the registry service.
//
// This is the one call that does not go to the Django API: /api/registry/* is routed to idp-registry,
// which encrypts the tarball and registers it with idp under its own service-account token. It has to
// be the platform host (app.infradots.com) -- api.infradots.com carries no registry route.
func (c *Client) PublishModule(orgName, name, provider, version string, tarball io.Reader) (*RegistryModuleVersion, error) {
	path := fmt.Sprintf("/api/registry/v1/modules/%s/%s/%s/%s",
		url.PathEscape(orgName), url.PathEscape(name), url.PathEscape(provider),
		url.PathEscape(version))
	req, err := http.NewRequest(http.MethodPost, c.url(path), tarball)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/gzip")
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, c.parseError(resp.StatusCode, body)
	}
	var out RegistryModuleVersion
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &out, nil
}
