package fastly

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
)

// MultiConstraint is a generic constraint for ToValue.
type MultiConstraint interface {
	[]string | ~string | ~int | int32 | ~int64 | uint | uint8 | uint32 | uint64 | float64 | ~bool
}

// ToValue converts *T to T.
// If v is nil, then return T's zero value.
func ToValue[T MultiConstraint](v *T) T {
	if v != nil {
		return *v
	}
	var zero T
	return zero
}

// IsNilOrEmpty reports whether v is nil or points to an empty string.
// Use it to validate required *string input fields so that both unset and
// empty values are rejected.
func IsNilOrEmpty(v *string) bool {
	return v == nil || *v == ""
}

// NullString is a helper that returns a pointer to the string value passed in
// or nil if the string is empty.
//
// NOTE: historically this has only been utilized by
// https://github.com/fastly/terraform-provider-fastly
func NullString(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

// NullInt is a helper that returns a pointer to the int value passed in
// or nil if the int is zero.
func NullInt(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

// -- Nullable helpers --

// Nullable represents a value that can be explicitly set to null in JSON output.
type Nullable[T any] struct {
	value *T
}

// NullValue returns a *Nullable that serializes to null.
func NullValue[T any]() *Nullable[T] {
	return &Nullable[T]{}
}

// NewNullable returns a *Nullable that serializes to the given value.
func NewNullable[T any](v T) *Nullable[T] {
	return &Nullable[T]{value: &v}
}

// ToNullable converts *T to *Nullable[T]. A nil pointer returns a Nullable
// that serializes to null; otherwise the pointed-to value is used.
func ToNullable[T any](v *T) *Nullable[T] {
	if v == nil {
		return NullValue[T]()
	}
	return NewNullable(*v)
}

// MarshalJSON implements the json.Marshaler interface.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if n.value == nil {
		return []byte("null"), nil
	}
	return json.Marshal(*n.value)
}

// EncodeValues implements github.com/google/go-querystring/query#Encoder
// interface. A null value cannot be form-encoded, because the API does not
// interpret an empty form value as null, so it returns an error.
func (n Nullable[T]) EncodeValues(key string, v *url.Values) error {
	if n.value == nil {
		return fmt.Errorf("%s: null cannot be form-encoded", key)
	}
	v.Set(key, fmt.Sprint(*n.value))
	return nil
}

// ToSafeURL produces a safe (no path traversal, no unsafe characters) URL
// from the path components passed in.
//
// Unlike the normal behavior of url.JoinPath, this function skips
// ".." components, ensuring that user-provided components cannot
// remove code-provided components from the resulting path.
func ToSafeURL(unsafeComponents ...string) string {
	safeComponents := make([]string, len(unsafeComponents))

	for i := range unsafeComponents {
		if unsafeComponents[i] != ".." {
			safeComponents[i] = url.PathEscape(unsafeComponents[i])
		}
	}

	// it is safe to ignore the error returned from JoinPath
	// because the only time it will be non-nil is if parsing
	// the base path fails, but that will not fail since it is
	// a constant "/" string
	result, _ := url.JoinPath("/", safeComponents...)
	return result
}

// infoResponse is used to pull the links and meta from the result.
type infoResponse struct {
	Links paginationInfo `json:"links"`
	Meta  metaInfo       `json:"meta"`
}

// paginationInfo stores links to searches related to the current one, showing
// any information about additional results being stored on another page.
type paginationInfo struct {
	First string `json:"first,omitempty"`
	Last  string `json:"last,omitempty"`
	Next  string `json:"next,omitempty"`
}

// metaInfo stores information about the result returned by the server.
type metaInfo struct {
	CurrentPage int `json:"current_page,omitempty"`
	PerPage     int `json:"per_page,omitempty"`
	RecordCount int `json:"record_count,omitempty"`
	TotalPages  int `json:"total_pages,omitempty"`
}

// getResponseInfo parses a response to get the pagination and metadata info.
func getResponseInfo(body io.Reader) (infoResponse, error) {
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return infoResponse{}, err
	}

	var info infoResponse
	if err := json.Unmarshal(bodyBytes, &info); err != nil {
		return infoResponse{}, err
	}
	return info, nil
}
