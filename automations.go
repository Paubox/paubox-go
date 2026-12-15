package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ListAutomations returns a page of automations.
//
// API: GET /automations
func (c *Client) ListAutomations(ctx context.Context, params *ListAutomationsParams) (*List[AutomationSummary], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "status", params.Status)
	}
	return callJSON[List[AutomationSummary]](ctx, c, http.MethodGet, withQuery("/automations", q), nil)
}

// CreateAutomation creates a disabled automation.
//
// API: POST /automations
func (c *Client) CreateAutomation(ctx context.Context, req *CreateAutomationRequest) (*ObjectRef, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateAutomation: request must not be nil")
	}
	if req.Name == "" {
		return nil, fmt.Errorf("paubox: CreateAutomation: Name must not be empty")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/automations", req)
}

// GetAutomationMetrics returns delivery and engagement metrics for
// automations.
//
// API: GET /automations/metrics
func (c *Client) GetAutomationMetrics(ctx context.Context, params *AutomationMetricsParams) (*Metrics, error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQueryList(q, "automation_id", params.AutomationIDs)
	}
	return callJSON[Metrics](ctx, c, http.MethodGet, withQuery("/automations/metrics", q), nil)
}

// GetAutomation returns an automation.
//
// API: GET /automations/{id}
func (c *Client) GetAutomation(ctx context.Context, id string) (*Automation, error) {
	p, err := pathSegment("GetAutomation", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[Automation](ctx, c, http.MethodGet, "/automations/"+p, nil)
}

// UpdateAutomation updates, enables or disables an automation.
//
// API: PATCH /automations/{id}
func (c *Client) UpdateAutomation(ctx context.Context, id string, req *UpdateAutomationRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateAutomation", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateAutomation: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/automations/"+p, req)
}

// DeleteAutomation deletes an automation.
//
// API: DELETE /automations/{id}
func (c *Client) DeleteAutomation(ctx context.Context, id string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteAutomation", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/automations/"+p, nil)
}

// DuplicateAutomation copies an automation into a new disabled one.
//
// API: POST /automations/{id}/duplicate
func (c *Client) DuplicateAutomation(ctx context.Context, id string) (*ObjectRef, error) {
	p, err := pathSegment("DuplicateAutomation", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/automations/"+p+"/duplicate", nil)
}

// StopAutomation disables an automation. req may be nil.
//
// API: POST /automations/{id}/stop
func (c *Client) StopAutomation(ctx context.Context, id string, req *StopAutomationRequest) (*AutomationStatus, error) {
	p, err := pathSegment("StopAutomation", "id", id)
	if err != nil {
		return nil, err
	}
	var body any
	if req != nil {
		body = req
	}
	return callJSON[AutomationStatus](ctx, c, http.MethodPost, "/automations/"+p+"/stop", body)
}

// ListAutomationRuns returns a page of an automation's runs.
//
// API: GET /automations/{id}/runs
func (c *Client) ListAutomationRuns(ctx context.Context, id string, params *ListAutomationRunsParams) (*List[AutomationRunSummary], error) {
	p, err := pathSegment("ListAutomationRuns", "id", id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQueryList(q, "status", params.Status)
		setQuery(q, "contact_id", params.ContactID)
	}
	return callJSON[List[AutomationRunSummary]](ctx, c, http.MethodGet, withQuery("/automations/"+p+"/runs", q), nil)
}

// GetAutomationRun returns one run of an automation with its steps.
//
// API: GET /automations/{id}/runs/{run_id}
func (c *Client) GetAutomationRun(ctx context.Context, id, runID string) (*AutomationRun, error) {
	p, err := pathSegment("GetAutomationRun", "id", id)
	if err != nil {
		return nil, err
	}
	r, err := pathSegment("GetAutomationRun", "runID", runID)
	if err != nil {
		return nil, err
	}
	return callJSON[AutomationRun](ctx, c, http.MethodGet, "/automations/"+p+"/runs/"+r, nil)
}
