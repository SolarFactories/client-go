package dtrack

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Since v5.0

type ExtensionService struct {
	client *Client
}

type ExtensionPoint struct {
	Name string `json:"name"`
}

type Extension struct {
	Name         string  `json:"name"`
	DisplayName  *string `json:"display_name,omitempty"` // Since v5.1
	Configurable bool    `json:"configurable"`
	Testable     bool    `json:"testable"`
}

type ExtensionTestCheckStatus string

const (
	ExtensionTestCheckStatusPassed  ExtensionTestCheckStatus = "PASSED"
	ExtensionTestCheckStatusFailed  ExtensionTestCheckStatus = "FAILED"
	ExtensionTestCheckStatusSkipped ExtensionTestCheckStatus = "SKIPPED"
)

type ExtensionTestCheck struct {
	Name    string                   `json:"name"`
	Status  ExtensionTestCheckStatus `json:"status"`
	Message *string                  `json:"message,omitempty"`
}

type ExtensionTestResult struct {
	Checks []ExtensionTestCheck `json:"checks"`
}

type ListExtensionPointsResponse struct {
	Items         []ExtensionPoint `json:"items"`
	Total         TotalCount       `json:"total"`
	NextPageToken *string          `json:"next_page_token,omitempty"`
}

type ListExtensionsResponse struct {
	Items         []Extension `json:"items"`
	Total         TotalCount  `json:"total"`
	NextPageToken *string     `json:"next_page_token,omitempty"`
}

type ExtensionIdentity struct {
	ExtensionPointName string `json:"extension_point_name"`
	ExtensionName      string `json:"extension_name"`
}

type ExtensionConfig struct {
	Config map[string]any `json:"config"`
}

// Custom UnmarshalJSON
type GetExtensionConfigSchemaResponse struct {
	SchemaURL string
	Schema    map[string]any
}

// Failed reports whether at least one check failed.
func (r ExtensionTestResult) Failed() bool {
	for _, check := range r.Checks {
		if check.Status == ExtensionTestCheckStatusFailed {
			return true
		}
	}
	return false
}

func (es ExtensionService) GetAllExtensionPoints(ctx context.Context) (r ListExtensionPointsResponse, err error) {
	err = es.client.assertServerVersionAtLeast("5.0.0")
	if err != nil {
		return
	}

	req, err := es.client.newRequest(ctx, http.MethodGet, "api/v2/extension-points")
	if err != nil {
		return
	}

	_, err = es.client.doRequest(req, &r)
	return
}

func (es ExtensionService) GetAllExtensions(ctx context.Context, extensionPoint string) (r ListExtensionsResponse, err error) {
	err = es.client.assertServerVersionAtLeast("5.0.0")
	if err != nil {
		return
	}

	req, err := es.client.newRequest(ctx, http.MethodGet, fmt.Sprintf("api/v2/extension-points/%s/extensions", url.PathEscape(extensionPoint)))
	if err != nil {
		return
	}

	_, err = es.client.doRequest(req, &r)
	return
}

func extensionPath(extension ExtensionIdentity, resource string) string {
	return fmt.Sprintf("api/v2/extension-points/%s/extensions/%s/%s",
		url.PathEscape(extension.ExtensionPointName), url.PathEscape(extension.ExtensionName), resource)
}

func (es ExtensionService) GetConfig(ctx context.Context, extension ExtensionIdentity) (cfg ExtensionConfig, err error) {
	err = es.client.assertServerVersionAtLeast("5.0.0")
	if err != nil {
		return
	}

	req, err := es.client.newRequest(ctx, http.MethodGet, extensionPath(extension, "config"))
	if err != nil {
		return
	}

	_, err = es.client.doRequest(req, &cfg)
	return
}

func (es ExtensionService) UpdateConfig(ctx context.Context, extension ExtensionIdentity, config ExtensionConfig) (err error) {
	err = es.client.assertServerVersionAtLeast("5.0.0")
	if err != nil {
		return
	}

	req, err := es.client.newRequest(ctx, http.MethodPut, extensionPath(extension, "config"), withBody(config), withAcceptContentType(""))
	if err != nil {
		return
	}

	_, err = es.client.doRequest(req, nil)
	return
}

func (es ExtensionService) GetConfigSchema(ctx context.Context, extension ExtensionIdentity) (schema GetExtensionConfigSchemaResponse, err error) {
	err = es.client.assertServerVersionAtLeast("5.0.0")
	if err != nil {
		return
	}

	req, err := es.client.newRequest(ctx, http.MethodGet, extensionPath(extension, "config-schema"))
	if err != nil {
		return
	}

	_, err = es.client.doRequest(req, &schema)
	return
}

func (es ExtensionService) Test(ctx context.Context, extension ExtensionIdentity, config ExtensionConfig) (result ExtensionTestResult, err error) {
	err = es.client.assertServerVersionAtLeast("5.0.0")
	if err != nil {
		return
	}

	req, err := es.client.newRequest(ctx, http.MethodPost, extensionPath(extension, "test"), withBody(config))
	if err != nil {
		return
	}

	_, err = es.client.doRequest(req, &result)
	return
}

func (r *GetExtensionConfigSchemaResponse) UnmarshalJSON(data []byte) error {
	var response map[string]any
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}

	r.SchemaURL, _ = response["$schema"].(string)
	delete(response, "$schema")
	r.Schema = response
	return nil
}
