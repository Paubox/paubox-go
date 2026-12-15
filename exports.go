package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ListExports returns a page of exports.
//
// API: GET /exports
func (c *Client) ListExports(ctx context.Context, params *ListParams) (*List[Export], error) {
	q := url.Values{}
	params.apply(q)
	return callJSON[List[Export]](ctx, c, http.MethodGet, withQuery("/exports", q), nil)
}

// CreateExport queues an export. Poll it with [Client.GetExport].
//
// API: POST /exports
func (c *Client) CreateExport(ctx context.Context, req *CreateExportRequest) (*Export, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateExport: request must not be nil")
	}
	if req.Type == "" {
		return nil, fmt.Errorf("paubox: CreateExport: Type must not be empty")
	}
	return callJSON[Export](ctx, c, http.MethodPost, "/exports", req)
}

// GetExport returns an export, with a fresh DownloadURL once it has
// completed.
//
// API: GET /exports/{id}
func (c *Client) GetExport(ctx context.Context, id string) (*Export, error) {
	p, err := pathSegment("GetExport", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[Export](ctx, c, http.MethodGet, "/exports/"+p, nil)
}

// ListAuditLog returns a page of audit log entries.
//
// API: GET /audit-log
func (c *Client) ListAuditLog(ctx context.Context, params *ListAuditLogParams) (*List[AuditEntry], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "actor_type", params.ActorType)
		setQuery(q, "actor_id", params.ActorID)
		setQuery(q, "action", params.Action)
		setQuery(q, "resource_type", params.ResourceType)
		setQuery(q, "resource_id", params.ResourceID)
		setQuery(q, "resource_name", params.ResourceName)
		setQuery(q, "start_date", params.StartDate)
		setQuery(q, "end_date", params.EndDate)
	}
	return callJSON[List[AuditEntry]](ctx, c, http.MethodGet, withQuery("/audit-log", q), nil)
}

// GetSettings returns the account's sending settings.
//
// API: GET /settings
func (c *Client) GetSettings(ctx context.Context) (*Settings, error) {
	return callJSON[Settings](ctx, c, http.MethodGet, "/settings", nil)
}

// UpdateSettings changes the account's sending settings and returns them.
//
// API: PATCH /settings
func (c *Client) UpdateSettings(ctx context.Context, req *UpdateSettingsRequest) (*Settings, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateSettings: request must not be nil")
	}
	return callJSON[Settings](ctx, c, http.MethodPatch, "/settings", req)
}
