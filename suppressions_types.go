package paubox

import "time"

// Suppression is an address on the suppression list, checked on every send.
type Suppression struct {
	Object    string    `json:"object"`
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Origin    string    `json:"origin"`
	SourceID  *string   `json:"source_id"`
	CreatedAt time.Time `json:"created_at"`
	Reason    string    `json:"reason"`
	Source    string    `json:"source"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateSuppressionRequest is the request for [Client.CreateSuppression].
// Reason is "hard_bounce", "complaint", "manual" or "unsubscribe".
type CreateSuppressionRequest struct {
	Email  string  `json:"email"`
	Reason string  `json:"reason,omitempty"`
	Source *string `json:"source,omitempty"`
}

// ListSuppressionsParams are the optional query parameters for
// [Client.ListSuppressions].
type ListSuppressionsParams struct {
	ListParams
	Origin string
	Reason string
}

// AddSuppressionsResponse is the result of [Client.AddSuppressions].
type AddSuppressionsResponse struct {
	Data []ObjectRef `json:"data"`
}

// RemoveSuppressionsRequest is the request for [Client.RemoveSuppressions].
// Set either Emails or IDs.
type RemoveSuppressionsRequest struct {
	Emails []string `json:"emails,omitempty"`
	IDs    []string `json:"ids,omitempty"`
}

// RemoveSuppressionsResponse is the result of [Client.RemoveSuppressions].
type RemoveSuppressionsResponse struct {
	Data []DeletedObject `json:"data"`
}
