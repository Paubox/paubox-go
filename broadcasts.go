package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func (p *MetricsParams) apply(q url.Values) {
	setQuery(q, "start_date", p.StartDate)
	setQuery(q, "end_date", p.EndDate)
	setQuery(q, "timezone", p.Timezone)
	setQuery(q, "granularity", p.Granularity)
	setQueryList(q, "metrics", p.Metrics)
	setQueryList(q, "dimensions", p.Dimensions)
}

// ListBroadcasts returns a page of broadcasts.
//
// API: GET /broadcasts
func (c *Client) ListBroadcasts(ctx context.Context, params *ListBroadcastsParams) (*List[BroadcastSummary], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "status", params.Status)
	}
	return callJSON[List[BroadcastSummary]](ctx, c, http.MethodGet, withQuery("/broadcasts", q), nil)
}

// CreateBroadcast creates a draft broadcast. Send it with
// [Client.SendBroadcast].
//
// API: POST /broadcasts
func (c *Client) CreateBroadcast(ctx context.Context, req *CreateBroadcastRequest) (*ObjectRef, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateBroadcast: request must not be nil")
	}
	if req.SegmentID == "" {
		return nil, fmt.Errorf("paubox: CreateBroadcast: SegmentID must not be empty")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/broadcasts", req)
}

// GetBroadcastMetrics returns delivery and engagement metrics for
// broadcasts.
//
// API: GET /broadcasts/metrics
func (c *Client) GetBroadcastMetrics(ctx context.Context, params *BroadcastMetricsParams) (*Metrics, error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQueryList(q, "broadcast_id", params.BroadcastIDs)
		setQueryList(q, "domain", params.Domains)
	}
	return callJSON[Metrics](ctx, c, http.MethodGet, withQuery("/broadcasts/metrics", q), nil)
}

// GetBroadcast returns a broadcast.
//
// API: GET /broadcasts/{id}
func (c *Client) GetBroadcast(ctx context.Context, id string) (*Broadcast, error) {
	p, err := pathSegment("GetBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[Broadcast](ctx, c, http.MethodGet, "/broadcasts/"+p, nil)
}

// UpdateBroadcast updates a draft broadcast.
//
// API: PATCH /broadcasts/{id}
func (c *Client) UpdateBroadcast(ctx context.Context, id string, req *UpdateBroadcastRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateBroadcast: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/broadcasts/"+p, req)
}

// DeleteBroadcast deletes a broadcast.
//
// API: DELETE /broadcasts/{id}
func (c *Client) DeleteBroadcast(ctx context.Context, id string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/broadcasts/"+p, nil)
}

// DuplicateBroadcast copies a broadcast into a new draft.
//
// API: POST /broadcasts/{id}/duplicate
func (c *Client) DuplicateBroadcast(ctx context.Context, id string) (*ObjectRef, error) {
	p, err := pathSegment("DuplicateBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/broadcasts/"+p+"/duplicate", nil)
}

// GetBroadcastAudience counts who a broadcast would be sent to now.
//
// API: GET /broadcasts/{id}/audience
func (c *Client) GetBroadcastAudience(ctx context.Context, id string) (*BroadcastAudience, error) {
	p, err := pathSegment("GetBroadcastAudience", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[BroadcastAudience](ctx, c, http.MethodGet, "/broadcasts/"+p+"/audience", nil)
}

// PreviewBroadcast renders a broadcast for a contact or test values. req may
// be nil.
//
// API: POST /broadcasts/{id}/preview
func (c *Client) PreviewBroadcast(ctx context.Context, id string, req *PreviewBroadcastRequest) (*RenderedEmail, error) {
	p, err := pathSegment("PreviewBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	var body any
	if req != nil {
		body = req
	}
	return callJSON[RenderedEmail](ctx, c, http.MethodPost, "/broadcasts/"+p+"/preview", body)
}

// SendTestBroadcast sends a broadcast to test addresses.
//
// API: POST /broadcasts/{id}/test
func (c *Client) SendTestBroadcast(ctx context.Context, id string, req *TestBroadcastRequest) (*TestBroadcastResult, error) {
	p, err := pathSegment("SendTestBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil || len(req.To) == 0 {
		return nil, fmt.Errorf("paubox: SendTestBroadcast: To must not be empty")
	}
	return callJSON[TestBroadcastResult](ctx, c, http.MethodPost, "/broadcasts/"+p+"/test", req)
}

// SendBroadcast sends or schedules a draft broadcast. req may be nil to send
// now.
//
// API: POST /broadcasts/{id}/send
func (c *Client) SendBroadcast(ctx context.Context, id string, req *SendBroadcastRequest) (*BroadcastStatus, error) {
	p, err := pathSegment("SendBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	var body any
	if req != nil {
		body = req
	}
	return callJSON[BroadcastStatus](ctx, c, http.MethodPost, "/broadcasts/"+p+"/send", body)
}

// CancelBroadcast cancels a scheduled or sending broadcast.
//
// API: POST /broadcasts/{id}/cancel
func (c *Client) CancelBroadcast(ctx context.Context, id string) (*BroadcastStatus, error) {
	p, err := pathSegment("CancelBroadcast", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[BroadcastStatus](ctx, c, http.MethodPost, "/broadcasts/"+p+"/cancel", nil)
}

// ListBroadcastRecipients returns a page of a broadcast's recipients who had
// the event recipientType ("sent", "delivered", "opened", "clicked",
// "bounced" and so on) at least once.
//
// API: GET /broadcasts/{id}/recipients
func (c *Client) ListBroadcastRecipients(ctx context.Context, id, recipientType string, params *ListBroadcastRecipientsParams) (*List[BroadcastRecipient], error) {
	p, err := pathSegment("ListBroadcastRecipients", "id", id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(recipientType) == "" {
		return nil, fmt.Errorf("paubox: ListBroadcastRecipients: recipientType must not be empty")
	}
	q := url.Values{}
	q.Set("type", recipientType)
	if params != nil {
		params.apply(q)
		setQuery(q, "email", params.Email)
		setQuery(q, "bounce_type", params.BounceType)
		setQuery(q, "url", params.URL)
	}
	return callJSON[List[BroadcastRecipient]](ctx, c, http.MethodGet, withQuery("/broadcasts/"+p+"/recipients", q), nil)
}

// ListBroadcastClickedLinks returns a page of the links clicked in a
// broadcast.
//
// API: GET /broadcasts/{id}/clicked-links
func (c *Client) ListBroadcastClickedLinks(ctx context.Context, id string, params *ListParams) (*List[ClickedLink], error) {
	p, err := pathSegment("ListBroadcastClickedLinks", "id", id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	params.apply(q)
	return callJSON[List[ClickedLink]](ctx, c, http.MethodGet, withQuery("/broadcasts/"+p+"/clicked-links", q), nil)
}
