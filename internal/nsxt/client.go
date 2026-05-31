/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package nsxt

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client represents an NSX-T API client
type Client struct {
	Host       string
	Username   string
	Password   string
	HTTPClient *http.Client
}

// SecurityGroup represents an NSX-T security group
type SecurityGroup struct {
	ID           string `json:"id,omitempty"`
	DisplayName  string `json:"display_name"`
	Description  string `json:"description,omitempty"`
	Tags         []Tag  `json:"tags,omitempty"`
	ResourceType string `json:"resource_type"`
	Path         string `json:"path,omitempty"`
}

// Tag represents an NSX-T tag
type Tag struct {
	Scope string `json:"scope,omitempty"`
	Tag   string `json:"tag"`
}

// NewClient creates a new NSX-T client
func NewClient(host, username, password string, insecure bool) *Client {
	return &Client{
		Host:     host,
		Username: username,
		Password: password,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: insecure,
				},
			},
		},
	}
}

// CreateSecurityGroup creates a security group in NSX-T
func (c *Client) CreateSecurityGroup(scope string, sg *SecurityGroup) (*SecurityGroup, error) {
	if sg.ID == "" {
		return nil, fmt.Errorf("security group ID is required")
	}

	sg.ResourceType = "Group"
	url := fmt.Sprintf("https://%s/policy/api/v1%s/groups/%s", c.Host, scope, sg.ID)

	body, err := json.Marshal(sg)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal security group: %w", err)
	}

	req, err := http.NewRequest(http.MethodPatch, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.Username, c.Password)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("failed to create security group: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result SecurityGroup
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetSecurityGroup retrieves a security group from NSX-T
func (c *Client) GetSecurityGroup(scope, id string) (*SecurityGroup, error) {
	url := fmt.Sprintf("https://%s/policy/api/v1%s/groups/%s", c.Host, scope, id)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.Username, c.Password)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	respBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("failed to get security group: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	var result SecurityGroup
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// UpdateSecurityGroup updates a security group in NSX-T
func (c *Client) UpdateSecurityGroup(scope string, sg *SecurityGroup) (*SecurityGroup, error) {
	// Update is the same as create with PATCH in NSX-T Policy API
	return c.CreateSecurityGroup(scope, sg)
}

// DeleteSecurityGroup deletes a security group from NSX-T
func (c *Client) DeleteSecurityGroup(scope, id string) error {
	url := fmt.Sprintf("https://%s/policy/api/v1%s/groups/%s", c.Host, scope, id)

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth(c.Username, c.Password)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil // Already deleted
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to delete security group: status=%d, body=%s", resp.StatusCode, string(respBody))
	}

	return nil
}
