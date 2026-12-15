package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ListEvents returns a page of event definitions, including the read-only
// system catalog.
//
// API: GET /events
func (c *Client) ListEvents(ctx context.Context, params *ListEventsParams) (*List[EventDefinition], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQueryBool(q, "system", params.System)
		setQuery(q, "search", params.Search)
	}
	return callJSON[List[EventDefinition]](ctx, c, http.MethodGet, withQuery("/events", q), nil)
}

// CreateEvent defines a custom event.
//
// API: POST /events
func (c *Client) CreateEvent(ctx context.Context, req *CreateEventRequest) (*ObjectRef, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateEvent: request must not be nil")
	}
	if req.Name == "" {
		return nil, fmt.Errorf("paubox: CreateEvent: Name must not be empty")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/events", req)
}

// SendEvent records an event for a contact, an email address or every
// member of a segment, starting matching automations.
//
// API: POST /events/send
func (c *Client) SendEvent(ctx context.Context, req *SendEventRequest) (*SendEventResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: SendEvent: request must not be nil")
	}
	if req.Event == "" {
		return nil, fmt.Errorf("paubox: SendEvent: Event must not be empty")
	}
	return callJSON[SendEventResponse](ctx, c, http.MethodPost, "/events/send", req)
}

// GetEvent returns an event definition. event is its id or name.
//
// API: GET /events/{id}
func (c *Client) GetEvent(ctx context.Context, event string) (*EventDefinition, error) {
	p, err := pathSegment("GetEvent", "event", event)
	if err != nil {
		return nil, err
	}
	return callJSON[EventDefinition](ctx, c, http.MethodGet, "/events/"+p, nil)
}

// UpdateEvent replaces an event definition's schema. event is its id or
// name.
//
// API: PATCH /events/{id}
func (c *Client) UpdateEvent(ctx context.Context, event string, req *UpdateEventRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateEvent", "event", event)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateEvent: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/events/"+p, req)
}

// DeleteEvent deletes an event definition. event is its id or name.
//
// API: DELETE /events/{id}
func (c *Client) DeleteEvent(ctx context.Context, event string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteEvent", "event", event)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/events/"+p, nil)
}
