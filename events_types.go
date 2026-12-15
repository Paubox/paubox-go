package paubox

import "time"

// EventDefinition is a custom or system event. Schema maps payload field
// names to "string", "number", "boolean" or "date".
type EventDefinition struct {
	Object    string            `json:"object"`
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Schema    map[string]string `json:"schema,omitempty"`
	System    bool              `json:"system"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// CreateEventRequest is the request for [Client.CreateEvent].
type CreateEventRequest struct {
	Name   string            `json:"name"`
	Schema map[string]string `json:"schema,omitempty"`
}

// UpdateEventRequest is the request for [Client.UpdateEvent].
type UpdateEventRequest struct {
	Schema map[string]string `json:"schema"`
}

// ListEventsParams are the optional query parameters for [Client.ListEvents].
type ListEventsParams struct {
	ListParams
	System *bool
	Search string
}

// SendEventRequest is the request for [Client.SendEvent]. Set exactly one of
// ContactID, Email or SegmentID. CreateContact creates an unknown contact
// when Email is set.
type SendEventRequest struct {
	Event         string         `json:"event"`
	ContactID     string         `json:"contact_id,omitempty"`
	Email         string         `json:"email,omitempty"`
	SegmentID     string         `json:"segment_id,omitempty"`
	Payload       map[string]any `json:"payload,omitempty"`
	CreateContact bool           `json:"create_contact,omitempty"`
	FirstName     *string        `json:"first_name,omitempty"`
	LastName      *string        `json:"last_name,omitempty"`
}

// SendEventResponse is the result of [Client.SendEvent].
type SendEventResponse struct {
	Object        string  `json:"object"`
	Event         string  `json:"event"`
	ContactID     *string `json:"contact_id"`
	SegmentID     *string `json:"segment_id"`
	ContactsCount *int    `json:"contacts_count"`
}
