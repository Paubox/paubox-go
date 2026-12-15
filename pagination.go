package paubox

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ListParams are the cursor paging parameters shared by every list endpoint
// under /v1/email that returns a [List]. Limit is 1-100 (server default 20).
// After returns the page after the given id, Before the page before it; set
// at most one of them.
type ListParams struct {
	Limit  *int
	After  string
	Before string
}

// List is a page of results: {"object":"list","has_more":bool,"data":[...]}.
type List[T any] struct {
	Object  string `json:"object"`
	HasMore bool   `json:"has_more"`
	Data    []T    `json:"data"`
}

// ObjectRef is the {"object","id"} envelope returned by creates and updates.
type ObjectRef struct {
	Object string `json:"object"`
	ID     string `json:"id"`
}

// DeletedObject is the {"object","id","deleted":true} envelope returned by
// deletes.
type DeletedObject struct {
	Object  string `json:"object"`
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

// Nullable is an update field that can be left unset, set to null or set to
// a value. The zero value is unset and is omitted from the request; use
// [Null] to clear the field and [Value] to set it.
type Nullable[T any] map[bool]T

// Value returns a [Nullable] set to v.
func Value[T any](v T) Nullable[T] {
	return Nullable[T]{true: v}
}

// Null returns a [Nullable] that sends null, clearing the field.
func Null[T any]() Nullable[T] {
	var zero T
	return Nullable[T]{false: zero}
}

// IsSet reports whether n is null or holds a value.
func (n Nullable[T]) IsSet() bool {
	return len(n) > 0
}

// IsNull reports whether n is set to null.
func (n Nullable[T]) IsNull() bool {
	_, hasValue := n[true]
	return n.IsSet() && !hasValue
}

// Get returns n's value and whether it holds one.
func (n Nullable[T]) Get() (T, bool) {
	v, ok := n[true]
	return v, ok
}

// MarshalJSON encodes n's value, or null when n holds none.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if v, ok := n[true]; ok {
		return json.Marshal(v)
	}
	return []byte("null"), nil
}

func (p *ListParams) apply(q url.Values) {
	if p == nil {
		return
	}
	if p.Limit != nil {
		q.Set("limit", strconv.Itoa(*p.Limit))
	}
	setQuery(q, "after", p.After)
	setQuery(q, "before", p.Before)
}

func setQuery(q url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func setQueryList(q url.Values, key string, values []string) {
	if len(values) > 0 {
		q.Set(key, strings.Join(values, ","))
	}
}

func setQueryBool(q url.Values, key string, value *bool) {
	if value != nil {
		q.Set(key, strconv.FormatBool(*value))
	}
}

func withQuery(path string, q url.Values) string {
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

func pathSegment(method, name, value string) (string, error) {
	if strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("paubox: %s: %s must not be empty", method, name)
	}
	if value == "." || value == ".." {
		return "", fmt.Errorf("paubox: %s: %s must not be %q", method, name, value)
	}
	return url.PathEscape(value), nil
}

func callJSON[T any](ctx context.Context, c *Client, method, path string, body any) (*T, error) {
	var out T
	if err := c.doJSON(ctx, method, path, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
