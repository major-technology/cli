package api

import (
	"fmt"
	"net/url"
)

// DesignSystem is one of the organization's design systems; the CLI decodes only what it uses.
type DesignSystem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// LatestVersion is nil before the system's first publish.
	LatestVersion *int `json:"latestVersion"`
}

// ApplicationDesignSystem is the design system an app is built with, at the version its repo holds.
type ApplicationDesignSystem struct {
	DesignSystem DesignSystem `json:"designSystem"`
	Version      int          `json:"version"`
}

// GetApplicationDesignSystem returns nil when the app is on no design system.
func (c *Client) GetApplicationDesignSystem(applicationID string) (*ApplicationDesignSystem, error) {
	var resp struct {
		Pin *ApplicationDesignSystem `json:"pin"`
	}
	err := c.doRequest("GET", "/applications/"+url.PathEscape(applicationID)+"/design-system", nil, &resp)
	return resp.Pin, err
}

// SetApplicationDesignSystem records the version of the design system the app's repo now holds.
func (c *Client) SetApplicationDesignSystem(applicationID, designSystemID string, version int) (*ApplicationDesignSystem, error) {
	var resp ApplicationDesignSystem
	body := map[string]any{"designSystemId": designSystemID, "version": version}
	err := c.doRequest("PUT", "/applications/"+url.PathEscape(applicationID)+"/design-system", body, &resp)
	return &resp, err
}

// GetDesignSystem reads a system through the app it goes into: a sandbox's token holds only its app.
func (c *Client) GetDesignSystem(applicationID, designSystemID string) (*DesignSystem, error) {
	var resp DesignSystem
	path := "/applications/" + url.PathEscape(applicationID) + "/design-systems/" + url.PathEscape(designSystemID)
	err := c.doRequest("GET", path, nil, &resp)
	return &resp, err
}

// GetDesignSystemPackageURL returns where to download a version's package, the zipped packages/design-system/.
func (c *Client) GetDesignSystemPackageURL(applicationID, designSystemID string, version int) (string, error) {
	path := fmt.Sprintf("/applications/%s/design-systems/%s/versions/%d/package", url.PathEscape(applicationID), url.PathEscape(designSystemID), version)
	var resp struct {
		DownloadURL string `json:"downloadUrl"`
	}
	err := c.doRequest("GET", path, nil, &resp)
	return resp.DownloadURL, err
}

// PublishDesignSystem publishes the system's pushed main as its next version, as its Publish button does.
func (c *Client) PublishDesignSystem(designSystemID string) error {
	return c.doRequest("POST", "/design-systems/"+url.PathEscape(designSystemID)+"/publish", map[string]any{}, nil)
}
