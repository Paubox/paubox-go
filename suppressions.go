package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ListSuppressions returns a page of suppressed addresses.
//
// API: GET /suppressions
func (c *Client) ListSuppressions(ctx context.Context, params *ListSuppressionsParams) (*List[Suppression], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "origin", params.Origin)
		setQuery(q, "reason", params.Reason)
	}
	return callJSON[List[Suppression]](ctx, c, http.MethodGet, withQuery("/suppressions", q), nil)
}

// CreateSuppression adds an address to the suppression list.
//
// API: POST /suppressions
func (c *Client) CreateSuppression(ctx context.Context, req *CreateSuppressionRequest) (*Suppression, error) {
	if req == nil || req.Email == "" {
		return nil, fmt.Errorf("paubox: CreateSuppression: Email must not be empty")
	}
	return callJSON[Suppression](ctx, c, http.MethodPost, "/suppressions", req)
}

// GetSuppression returns a suppression by id or email address.
//
// API: GET /suppressions/{suppression}
func (c *Client) GetSuppression(ctx context.Context, suppression string) (*Suppression, error) {
	p, err := pathSegment("GetSuppression", "suppression", suppression)
	if err != nil {
		return nil, err
	}
	return callJSON[Suppression](ctx, c, http.MethodGet, "/suppressions/"+p, nil)
}

// DeleteSuppression removes a suppression by id or email address.
//
// API: DELETE /suppressions/{suppression}
func (c *Client) DeleteSuppression(ctx context.Context, suppression string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteSuppression", "suppression", suppression)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/suppressions/"+p, nil)
}

// AddSuppressions adds several addresses to the suppression list.
//
// API: POST /suppressions/batch/add
func (c *Client) AddSuppressions(ctx context.Context, emails []string) (*AddSuppressionsResponse, error) {
	if len(emails) == 0 {
		return nil, fmt.Errorf("paubox: AddSuppressions: emails must not be empty")
	}
	return callJSON[AddSuppressionsResponse](ctx, c, http.MethodPost, "/suppressions/batch/add", map[string][]string{"emails": emails})
}

// RemoveSuppressions removes several suppressions by email or by id.
//
// API: POST /suppressions/batch/remove
func (c *Client) RemoveSuppressions(ctx context.Context, req *RemoveSuppressionsRequest) (*RemoveSuppressionsResponse, error) {
	if req == nil || (len(req.Emails) == 0 && len(req.IDs) == 0) {
		return nil, fmt.Errorf("paubox: RemoveSuppressions: one of Emails or IDs must be set")
	}
	return callJSON[RemoveSuppressionsResponse](ctx, c, http.MethodPost, "/suppressions/batch/remove", req)
}
