package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ListSegments returns a page of segments.
//
// API: GET /segments
func (c *Client) ListSegments(ctx context.Context, params *ListSegmentsParams) (*List[Segment], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "type", params.Type)
	}
	return callJSON[List[Segment]](ctx, c, http.MethodGet, withQuery("/segments", q), nil)
}

// CreateSegment creates a segment.
//
// API: POST /segments
func (c *Client) CreateSegment(ctx context.Context, req *CreateSegmentRequest) (*CreateSegmentResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateSegment: request must not be nil")
	}
	if req.Name == "" {
		return nil, fmt.Errorf("paubox: CreateSegment: Name must not be empty")
	}
	return callJSON[CreateSegmentResponse](ctx, c, http.MethodPost, "/segments", req)
}

// PreviewSegment counts and samples the contacts a filter matches.
//
// API: POST /segments/preview
func (c *Client) PreviewSegment(ctx context.Context, req *PreviewSegmentRequest) (*SegmentPreview, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: PreviewSegment: request must not be nil")
	}
	return callJSON[SegmentPreview](ctx, c, http.MethodPost, "/segments/preview", req)
}

// GetSegmentMetrics returns contact counts for segments.
//
// API: GET /segments/metrics
func (c *Client) GetSegmentMetrics(ctx context.Context, params *SegmentMetricsParams) (*SegmentMetrics, error) {
	q := url.Values{}
	if params != nil {
		setQueryList(q, "metrics", params.Metrics)
		setQueryList(q, "dimensions", params.Dimensions)
		setQueryList(q, "segment_id", params.SegmentIDs)
	}
	return callJSON[SegmentMetrics](ctx, c, http.MethodGet, withQuery("/segments/metrics", q), nil)
}

// GetSegment returns a segment.
//
// API: GET /segments/{id}
func (c *Client) GetSegment(ctx context.Context, id string) (*Segment, error) {
	p, err := pathSegment("GetSegment", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[Segment](ctx, c, http.MethodGet, "/segments/"+p, nil)
}

// UpdateSegment renames a segment or changes its filter.
//
// API: PATCH /segments/{id}
func (c *Client) UpdateSegment(ctx context.Context, id string, req *UpdateSegmentRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateSegment", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateSegment: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/segments/"+p, req)
}

// DeleteSegment deletes a segment.
//
// API: DELETE /segments/{id}
func (c *Client) DeleteSegment(ctx context.Context, id string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteSegment", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/segments/"+p, nil)
}

// ListSegmentContacts returns a page of a segment's contacts.
//
// API: GET /segments/{id}/contacts
func (c *Client) ListSegmentContacts(ctx context.Context, id string, params *ListParams) (*List[ContactSummary], error) {
	p, err := pathSegment("ListSegmentContacts", "id", id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	params.apply(q)
	return callJSON[List[ContactSummary]](ctx, c, http.MethodGet, withQuery("/segments/"+p+"/contacts", q), nil)
}

// LinkFormToSegment links a Paubox Form to a segment, so the form's
// submissions add contacts to it.
//
// API: POST /segments/{id}/forms
func (c *Client) LinkFormToSegment(ctx context.Context, segmentID, formID string) (*ObjectRef, error) {
	p, err := pathSegment("LinkFormToSegment", "segmentID", segmentID)
	if err != nil {
		return nil, err
	}
	if formID == "" {
		return nil, fmt.Errorf("paubox: LinkFormToSegment: formID must not be empty")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/segments/"+p+"/forms", map[string]string{"form_id": formID})
}

// UnlinkFormFromSegment removes a Paubox Form's link to a segment.
//
// API: DELETE /segments/{id}/forms/{form_id}
func (c *Client) UnlinkFormFromSegment(ctx context.Context, segmentID, formID string) (*ObjectRef, error) {
	p, err := pathSegment("UnlinkFormFromSegment", "segmentID", segmentID)
	if err != nil {
		return nil, err
	}
	f, err := pathSegment("UnlinkFormFromSegment", "formID", formID)
	if err != nil {
		return nil, err
	}
	return callJSON[ObjectRef](ctx, c, http.MethodDelete, "/segments/"+p+"/forms/"+f, nil)
}

// ListTopics returns a page of topics.
//
// API: GET /topics
func (c *Client) ListTopics(ctx context.Context, params *ListParams) (*List[Topic], error) {
	q := url.Values{}
	params.apply(q)
	return callJSON[List[Topic]](ctx, c, http.MethodGet, withQuery("/topics", q), nil)
}

// CreateTopic creates a topic.
//
// API: POST /topics
func (c *Client) CreateTopic(ctx context.Context, req *CreateTopicRequest) (*ObjectRef, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateTopic: request must not be nil")
	}
	if req.Name == "" {
		return nil, fmt.Errorf("paubox: CreateTopic: Name must not be empty")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/topics", req)
}

// GetTopic returns a topic.
//
// API: GET /topics/{id}
func (c *Client) GetTopic(ctx context.Context, id string) (*Topic, error) {
	p, err := pathSegment("GetTopic", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[Topic](ctx, c, http.MethodGet, "/topics/"+p, nil)
}

// UpdateTopic updates a topic.
//
// API: PATCH /topics/{id}
func (c *Client) UpdateTopic(ctx context.Context, id string, req *UpdateTopicRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateTopic", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateTopic: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/topics/"+p, req)
}

// DeleteTopic deletes a topic.
//
// API: DELETE /topics/{id}
func (c *Client) DeleteTopic(ctx context.Context, id string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteTopic", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/topics/"+p, nil)
}
