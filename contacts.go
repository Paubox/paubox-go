package paubox

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

// ListContacts returns a page of contacts, newest first.
//
// API: GET /contacts
func (c *Client) ListContacts(ctx context.Context, params *ListContactsParams) (*List[ContactSummary], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "segment_id", params.SegmentID)
		setQuery(q, "search", params.Search)
		setQueryBool(q, "deleted", params.Deleted)
		setQueryList(q, "status", params.Status)
	}
	return callJSON[List[ContactSummary]](ctx, c, http.MethodGet, withQuery("/contacts", q), nil)
}

// CreateContact creates a contact.
//
// API: POST /contacts
func (c *Client) CreateContact(ctx context.Context, req *CreateContactRequest) (*CreateContactResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateContact: request must not be nil")
	}
	if req.Email == "" {
		return nil, fmt.Errorf("paubox: CreateContact: Email must not be empty")
	}
	return callJSON[CreateContactResponse](ctx, c, http.MethodPost, "/contacts", req)
}

// GetContact returns a contact. contact is the contact's id or email address.
//
// API: GET /contacts/{contact}
func (c *Client) GetContact(ctx context.Context, contact string) (*Contact, error) {
	p, err := pathSegment("GetContact", "contact", contact)
	if err != nil {
		return nil, err
	}
	return callJSON[Contact](ctx, c, http.MethodGet, "/contacts/"+p, nil)
}

// UpdateContact updates a contact. contact is the contact's id or email
// address.
//
// API: PATCH /contacts/{contact}
func (c *Client) UpdateContact(ctx context.Context, contact string, req *UpdateContactRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateContact", "contact", contact)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateContact: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/contacts/"+p, req)
}

// DeleteContact soft-deletes a contact. contact is the contact's id or email
// address.
//
// API: DELETE /contacts/{contact}
func (c *Client) DeleteContact(ctx context.Context, contact string) (*DeleteContactResponse, error) {
	p, err := pathSegment("DeleteContact", "contact", contact)
	if err != nil {
		return nil, err
	}
	return callJSON[DeleteContactResponse](ctx, c, http.MethodDelete, "/contacts/"+p, nil)
}

// RestoreContact restores a soft-deleted contact.
//
// API: POST /contacts/{contact}/restore
func (c *Client) RestoreContact(ctx context.Context, contact string) (*ObjectRef, error) {
	p, err := pathSegment("RestoreContact", "contact", contact)
	if err != nil {
		return nil, err
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/contacts/"+p+"/restore", nil)
}

// ListContactSegments returns the segments a contact belongs to.
//
// API: GET /contacts/{contact}/segments
func (c *Client) ListContactSegments(ctx context.Context, contact string, params *ListParams) (*List[ContactSegment], error) {
	p, err := pathSegment("ListContactSegments", "contact", contact)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	params.apply(q)
	return callJSON[List[ContactSegment]](ctx, c, http.MethodGet, withQuery("/contacts/"+p+"/segments", q), nil)
}

// AddContactToSegment adds a contact to a static segment.
//
// API: POST /contacts/{contact}/segments/{segment_id}
func (c *Client) AddContactToSegment(ctx context.Context, contact, segmentID string) (*ObjectRef, error) {
	p, err := pathSegment("AddContactToSegment", "contact", contact)
	if err != nil {
		return nil, err
	}
	s, err := pathSegment("AddContactToSegment", "segmentID", segmentID)
	if err != nil {
		return nil, err
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/contacts/"+p+"/segments/"+s, nil)
}

// RemoveContactFromSegment removes a contact from a static segment.
//
// API: DELETE /contacts/{contact}/segments/{segment_id}
func (c *Client) RemoveContactFromSegment(ctx context.Context, contact, segmentID string) (*DeletedObject, error) {
	p, err := pathSegment("RemoveContactFromSegment", "contact", contact)
	if err != nil {
		return nil, err
	}
	s, err := pathSegment("RemoveContactFromSegment", "segmentID", segmentID)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/contacts/"+p+"/segments/"+s, nil)
}

// ListContactTopics returns a contact's topic subscriptions.
//
// API: GET /contacts/{contact}/topics
func (c *Client) ListContactTopics(ctx context.Context, contact string, params *ListParams) (*List[ContactTopic], error) {
	p, err := pathSegment("ListContactTopics", "contact", contact)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	params.apply(q)
	return callJSON[List[ContactTopic]](ctx, c, http.MethodGet, withQuery("/contacts/"+p+"/topics", q), nil)
}

// UpdateContactTopics sets a contact's subscriptions to the given topics.
//
// API: PATCH /contacts/{contact}/topics
func (c *Client) UpdateContactTopics(ctx context.Context, contact string, req *UpdateContactTopicsRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateContactTopics", "contact", contact)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateContactTopics: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/contacts/"+p+"/topics", req)
}

// ListContactActivity returns a contact's activity feed.
//
// API: GET /contacts/{contact}/activity
func (c *Client) ListContactActivity(ctx context.Context, contact string, params *ListContactActivityParams) (*List[ContactActivity], error) {
	p, err := pathSegment("ListContactActivity", "contact", contact)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "type", params.Type)
	}
	return callJSON[List[ContactActivity]](ctx, c, http.MethodGet, withQuery("/contacts/"+p+"/activity", q), nil)
}

// GetContactEngagement returns a contact's engagement summary.
//
// API: GET /contacts/{contact}/engagement
func (c *Client) GetContactEngagement(ctx context.Context, contact string) (*ContactEngagement, error) {
	p, err := pathSegment("GetContactEngagement", "contact", contact)
	if err != nil {
		return nil, err
	}
	return callJSON[ContactEngagement](ctx, c, http.MethodGet, "/contacts/"+p+"/engagement", nil)
}

// ListContactConsentHistory returns a contact's subscription changes.
//
// API: GET /contacts/{contact}/consent-history
func (c *Client) ListContactConsentHistory(ctx context.Context, contact string, params *ListParams) (*List[ConsentRecord], error) {
	p, err := pathSegment("ListContactConsentHistory", "contact", contact)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	params.apply(q)
	return callJSON[List[ConsentRecord]](ctx, c, http.MethodGet, withQuery("/contacts/"+p+"/consent-history", q), nil)
}

// ListContactProperties returns a page of contact property definitions.
//
// API: GET /contact-properties
func (c *Client) ListContactProperties(ctx context.Context, params *ListParams) (*List[ContactProperty], error) {
	q := url.Values{}
	params.apply(q)
	return callJSON[List[ContactProperty]](ctx, c, http.MethodGet, withQuery("/contact-properties", q), nil)
}

// CreateContactProperty defines a contact property.
//
// API: POST /contact-properties
func (c *Client) CreateContactProperty(ctx context.Context, req *CreateContactPropertyRequest) (*ObjectRef, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateContactProperty: request must not be nil")
	}
	if req.Key == "" {
		return nil, fmt.Errorf("paubox: CreateContactProperty: Key must not be empty")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPost, "/contact-properties", req)
}

// GetContactProperty returns a contact property definition.
//
// API: GET /contact-properties/{id}
func (c *Client) GetContactProperty(ctx context.Context, id string) (*ContactProperty, error) {
	p, err := pathSegment("GetContactProperty", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[ContactProperty](ctx, c, http.MethodGet, "/contact-properties/"+p, nil)
}

// UpdateContactProperty updates a contact property's label or fallback value.
//
// API: PATCH /contact-properties/{id}
func (c *Client) UpdateContactProperty(ctx context.Context, id string, req *UpdateContactPropertyRequest) (*ObjectRef, error) {
	p, err := pathSegment("UpdateContactProperty", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: UpdateContactProperty: request must not be nil")
	}
	return callJSON[ObjectRef](ctx, c, http.MethodPatch, "/contact-properties/"+p, req)
}

// DeleteContactProperty deletes a contact property definition.
//
// API: DELETE /contact-properties/{id}
func (c *Client) DeleteContactProperty(ctx context.Context, id string) (*DeletedObject, error) {
	p, err := pathSegment("DeleteContactProperty", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[DeletedObject](ctx, c, http.MethodDelete, "/contact-properties/"+p, nil)
}

// ListContactImports returns a page of contact imports.
//
// API: GET /contacts/imports
func (c *Client) ListContactImports(ctx context.Context, params *ListContactImportsParams) (*List[ContactImport], error) {
	q := url.Values{}
	if params != nil {
		params.apply(q)
		setQuery(q, "status", params.Status)
	}
	return callJSON[List[ContactImport]](ctx, c, http.MethodGet, withQuery("/contacts/imports", q), nil)
}

// CreateContactImport creates an import and returns it with a presigned
// Upload to send the file to.
//
// API: POST /contacts/imports
func (c *Client) CreateContactImport(ctx context.Context, req *CreateContactImportRequest) (*ContactImport, error) {
	if req == nil {
		return nil, fmt.Errorf("paubox: CreateContactImport: request must not be nil")
	}
	if req.FileName == "" {
		return nil, fmt.Errorf("paubox: CreateContactImport: FileName must not be empty")
	}
	return callJSON[ContactImport](ctx, c, http.MethodPost, "/contacts/imports", req)
}

// GetContactImport returns a contact import.
//
// API: GET /contacts/imports/{id}
func (c *Client) GetContactImport(ctx context.Context, id string) (*ContactImport, error) {
	p, err := pathSegment("GetContactImport", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[ContactImport](ctx, c, http.MethodGet, "/contacts/imports/"+p, nil)
}

// PreviewContactImport returns an uploaded import file's headers, sample
// rows and suggested column map.
//
// API: GET /contacts/imports/{id}/preview
func (c *Client) PreviewContactImport(ctx context.Context, id string) (*ContactImportPreview, error) {
	p, err := pathSegment("PreviewContactImport", "id", id)
	if err != nil {
		return nil, err
	}
	return callJSON[ContactImportPreview](ctx, c, http.MethodGet, "/contacts/imports/"+p+"/preview", nil)
}

// StartContactImport starts an uploaded import with the given column map.
//
// API: POST /contacts/imports/{id}/start
func (c *Client) StartContactImport(ctx context.Context, id string, req *StartContactImportRequest) (*ContactImport, error) {
	p, err := pathSegment("StartContactImport", "id", id)
	if err != nil {
		return nil, err
	}
	if req == nil {
		return nil, fmt.Errorf("paubox: StartContactImport: request must not be nil")
	}
	return callJSON[ContactImport](ctx, c, http.MethodPost, "/contacts/imports/"+p+"/start", req)
}
