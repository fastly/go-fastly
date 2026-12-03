package fastly

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Backend represents a backend response from the Fastly API.
type Backend struct {
	Address             *string    `mapstructure:"address"`
	AutoLoadbalance     *bool      `mapstructure:"auto_loadbalance"`
	BetweenBytesTimeout *int       `mapstructure:"between_bytes_timeout"`
	Comment             *string    `mapstructure:"comment"`
	ConnectTimeout      *int       `mapstructure:"connect_timeout"`
	CreatedAt           *time.Time `mapstructure:"created_at"`
	DeletedAt           *time.Time `mapstructure:"deleted_at"`
	ErrorThreshold      *int       `mapstructure:"error_threshold"`
	FirstByteTimeout    *int       `mapstructure:"first_byte_timeout"`
	HealthCheck         *string    `mapstructure:"healthcheck"`
	Hostname            *string    `mapstructure:"hostname"`
	IAMExternalID       *string    `mapstructure:"iam_external_id"`
	IAMProduct          *string    `mapstructure:"iam_product"`
	IAMRegion           *string    `mapstructure:"iam_region"`
	IAMRole             *string    `mapstructure:"iam_role"`
	IAMVendor           *string    `mapstructure:"iam_vendor"`
	KeepAliveTime       *int       `mapstructure:"keepalive_time"`
	MaxConn             *int       `mapstructure:"max_conn"`
	MaxUse              *int       `mapstructure:"max_use"`
	MaxLifetime         *int       `mapstructure:"max_lifetime"`
	MaxTLSVersion       *string    `mapstructure:"max_tls_version"`
	MinTLSVersion       *string    `mapstructure:"min_tls_version"`
	Name                *string    `mapstructure:"name"`
	OverrideHost        *string    `mapstructure:"override_host"`
	Port                *int       `mapstructure:"port"`
	PreferIPv6          *bool      `mapstructure:"prefer_ipv6"`
	RequestCondition    *string    `mapstructure:"request_condition"`
	ShareKey            *string    `mapstructure:"share_key"`
	SSLCACert           *string    `mapstructure:"ssl_ca_cert"`
	SSLCertHostname     *string    `mapstructure:"ssl_cert_hostname"`
	SSLCheckCert        *bool      `mapstructure:"ssl_check_cert"`
	SSLCiphers          *string    `mapstructure:"ssl_ciphers"`
	SSLClientCert       *string    `mapstructure:"ssl_client_cert"`
	SSLClientKey        *string    `mapstructure:"ssl_client_key"`
	SSLEnablePQKEX      *bool      `mapstructure:"ssl_enable_pq_kex"`
	SSLSNIHostname      *string    `mapstructure:"ssl_sni_hostname"`
	ServiceID           *string    `mapstructure:"service_id"`
	ServiceVersion      *int       `mapstructure:"version"`
	Shield              *string    `mapstructure:"shield"`
	TCPKeepAliveEnable  *bool      `mapstructure:"tcp_keepalive_enable"`
	TCPKeepAliveIntvl   *int       `mapstructure:"tcp_keepalive_interval"`
	TCPKeepAliveProbes  *int       `mapstructure:"tcp_keepalive_probes"`
	TCPKeepAliveTime    *int       `mapstructure:"tcp_keepalive_time"`
	UpdatedAt           *time.Time `mapstructure:"updated_at"`
	UseSSL              *bool      `mapstructure:"use_ssl"`
	Weight              *int       `mapstructure:"weight"`
}

// ListBackendsInput is used as input to the ListBackends function.
type ListBackendsInput struct {
	// ServiceID is the ID of the service (required).
	ServiceID string
	// ServiceVersion is the specific configuration version (required).
	ServiceVersion int
}

// ListBackends retrieves all resources.
func (c *Client) ListBackends(ctx context.Context, i *ListBackendsInput) ([]*Backend, error) {
	if i.ServiceID == "" {
		return nil, ErrMissingServiceID
	}
	if i.ServiceVersion == 0 {
		return nil, ErrMissingServiceVersion
	}

	path := ToSafeURL("service", i.ServiceID, "version", strconv.Itoa(i.ServiceVersion), "backend")

	resp, err := c.Get(ctx, path, CreateRequestOptions())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var bs []*Backend
	if err := DecodeBodyMap(resp.Body, &bs); err != nil {
		return nil, err
	}
	return bs, nil
}

// CreateBackendInput is used as input to the CreateBackend function.
type CreateBackendInput struct {
	// Address is a hostname, IPv4, or IPv6 address for the backend.
	Address *string `json:"address,omitempty" url:"address,omitempty"`
	// AutoLoadbalance is whether or not this backend should be automatically load balanced.
	AutoLoadbalance *Compatibool `json:"auto_loadbalance,omitempty" url:"auto_loadbalance,omitempty"`
	// BetweenBytesTimeout is the maximum duration in milliseconds that Fastly will wait while receiving no data on a download from a backend.
	BetweenBytesTimeout *int `json:"between_bytes_timeout,omitempty" url:"between_bytes_timeout,omitempty"`
	// Comment is a freeform descriptive note.
	Comment *string `json:"comment,omitempty" url:"comment,omitempty"`
	// ConnectTimeout is the maximum duration in milliseconds to wait for a connection to this backend to be established.
	ConnectTimeout *int `json:"connect_timeout,omitempty" url:"connect_timeout,omitempty"`
	// ErrorThreshold is the number of errors to allow before the Backend is marked as down.
	ErrorThreshold *int `json:"error_threshold,omitempty" url:"error_threshold,omitempty"`
	// FirstByteTimeout is how long to wait for the first bytes in milliseconds.
	FirstByteTimeout *int `json:"first_byte_timeout,omitempty" url:"first_byte_timeout,omitempty"`
	// HealthCheck is the name of the healthcheck to use with this backend.
	HealthCheck *string `json:"healthcheck,omitempty" url:"healthcheck,omitempty"`
	// IAMExternalID is the external ID used by the IAM provider.
	IAMExternalID *string `json:"iam_external_id,omitempty" url:"iam_external_id,omitempty"`
	// IAMProduct is the product element used in the IAM signature.
	IAMProduct *string `json:"iam_product,omitempty" url:"iam_product,omitempty"`
	// IAMRegion is the region used in the IAM signature and for endpoint selection.
	IAMRegion *string `json:"iam_region,omitempty" url:"iam_region,omitempty"`
	// IAMRole is the fully-qualified role name provided by the IAM provider.
	IAMRole *string `json:"iam_role,omitempty" url:"iam_role,omitempty"`
	// IAMVendor is the label which identifies the storage vendor.
	IAMVendor *string `json:"iam_vendor,omitempty" url:"iam_vendor,omitempty"`
	// KeepAliveTime is how long in seconds to keep a persistent connection to the backend between requests.
	KeepAliveTime *int `json:"keepalive_time,omitempty" url:"keepalive_time,omitempty"`
	// MaxConn is the maximum number of concurrent connections this backend will accept.
	MaxConn *int `json:"max_conn,omitempty" url:"max_conn,omitempty"`
	// MaxUse is the maximum number of times an HTTP keepalive connection can be used. `0` is unlimited.
	MaxUse *int `json:"max_use,omitempty" url:"max_use,omitempty"`
	// MaxLifetime is the upper bound in milliseconds for how long an HTTP keepalive connection can be open before it is no longer used. `0` is unlimited.
	MaxLifetime *int `json:"max_lifetime,omitempty" url:"max_lifetime,omitempty"`
	// MaxTLSVersion is the maximum allowed TLS version on SSL connections to this backend.
	MaxTLSVersion *string `json:"max_tls_version,omitempty" url:"max_tls_version,omitempty"`
	// MinTLSVersion is the minimum allowed TLS version on SSL connections to this backend.
	MinTLSVersion *string `json:"min_tls_version,omitempty" url:"min_tls_version,omitempty"`
	// Name is the name of the backend.
	Name *string `json:"name,omitempty" url:"name,omitempty"`
	// OverrideHost is, if set, will replace the client-supplied HTTP Host header on connections to this backend.
	OverrideHost *string `json:"override_host,omitempty" url:"override_host,omitempty"`
	// Port is the port on which the backend server is listening for connections from Fastly.
	Port *int `json:"port,omitempty" url:"port,omitempty"`
	// PreferIPv6 indicates whether IPv6 results should be preferred when DNS is used to obtain addresses for the backend.
	PreferIPv6 *Compatibool `json:"prefer_ipv6,omitempty" url:"prefer_ipv6,omitempty"`
	// RequestCondition is the name of a Condition, which if satisfied, will select this backend during a request.
	RequestCondition *string `json:"request_condition,omitempty" url:"request_condition,omitempty"`
	// ShareKey is a value that when shared across backends will enable those backends to share the same health check.
	ShareKey *string `json:"share_key,omitempty" url:"share_key,omitempty"`
	// SSLCACert is a CA certificate attached to origin.
	SSLCACert *string `json:"ssl_ca_cert,omitempty" url:"ssl_ca_cert,omitempty"`
	// SSLCertHostname is an overrides ssl_hostname, but only for cert verification.
	SSLCertHostname *string `json:"ssl_cert_hostname,omitempty" url:"ssl_cert_hostname,omitempty"`
	// SSLCheckCert forces being strict on checking SSL certs.
	SSLCheckCert *Compatibool `json:"ssl_check_cert,omitempty" url:"ssl_check_cert,omitempty"`
	// SSLCiphers is a list of OpenSSL ciphers to support for connections to this origin.
	SSLCiphers *string `json:"ssl_ciphers,omitempty" url:"ssl_ciphers,omitempty"`
	// SSLClientCert is a client certificate attached to origin.
	SSLClientCert *string `json:"ssl_client_cert,omitempty" url:"ssl_client_cert,omitempty"`
	// SSLClientKey is a client key attached to origin.
	SSLClientKey *string `json:"ssl_client_key,omitempty" url:"ssl_client_key,omitempty"`
	// SSLEnablePQKEX enables post-quantum key exchange for TLS connections to this backend.
	SSLEnablePQKEX *bool `json:"ssl_enable_pq_kex,omitempty" url:"ssl_enable_pq_kex,omitempty"`
	// SSLSNIHostname overrides ssl_hostname, but only for SNI in the handshake. Does not affect cert validation at all.
	SSLSNIHostname *string `json:"ssl_sni_hostname,omitempty" url:"ssl_sni_hostname,omitempty"`
	// ServiceID is the ID of the service (required).
	ServiceID string `json:"-" url:"-"`
	// ServiceVersion is the specific configuration version (required).
	ServiceVersion int `json:"-" url:"-"`
	// Shield is an identifier of the POP to use as a shield.
	Shield *string `json:"shield,omitempty" url:"shield,omitempty"`
	// TCPKeepAliveEnable is whether to enable TCP keepalives to this backend.
	TCPKeepAliveEnable *bool `json:"tcp_keepalive_enable,omitempty" url:"tcp_keepalive_enable,omitempty"`
	// TCPKeepAliveIntvl is how long to wait between each TCP keepalive probe sent to this backend.
	TCPKeepAliveIntvl *int `json:"tcp_keepalive_interval,omitempty" url:"tcp_keepalive_interval,omitempty"`
	// TCPKeepAliveProbes is how many unacknowledged TCP keepalive probes to send to this backend before it's considered dead.
	TCPKeepAliveProbes *int `json:"tcp_keepalive_probes,omitempty" url:"tcp_keepalive_probes,omitempty"`
	// TCPKeepAliveTime is how long to wait after the last sent data before sending TCP keepalive probes.
	TCPKeepAliveTime *int `json:"tcp_keepalive_time,omitempty" url:"tcp_keepalive_time,omitempty"`
	// UseSSL indicates whether or not to require TLS for connections to this backend.
	UseSSL *Compatibool `json:"use_ssl,omitempty" url:"use_ssl,omitempty"`
	// Weight is the weight used to load balance this backend against others.
	Weight *int `json:"weight,omitempty" url:"weight,omitempty"`
}

// MarshalJSON implements the json.Marshaler interface.
//
// CreateBackend only sends a JSON body when SSLEnablePQKEX is set. See
// UpdateBackendInput.MarshalJSON for why empty strings are sent as null.
func (i CreateBackendInput) MarshalJSON() ([]byte, error) {
	type alias CreateBackendInput
	b, err := json.Marshal(alias(i))
	if err != nil {
		return nil, err
	}
	return nullEmptyStrings(b, map[string]*string{
		"healthcheck":       i.HealthCheck,
		"iam_external_id":   i.IAMExternalID,
		"iam_product":       i.IAMProduct,
		"iam_region":        i.IAMRegion,
		"iam_role":          i.IAMRole,
		"iam_vendor":        i.IAMVendor,
		"max_tls_version":   i.MaxTLSVersion,
		"min_tls_version":   i.MinTLSVersion,
		"override_host":     i.OverrideHost,
		"request_condition": i.RequestCondition,
		"share_key":         i.ShareKey,
		"shield":            i.Shield,
		"ssl_ca_cert":       i.SSLCACert,
		"ssl_cert_hostname": i.SSLCertHostname,
		"ssl_ciphers":       i.SSLCiphers,
		"ssl_client_cert":   i.SSLClientCert,
		"ssl_client_key":    i.SSLClientKey,
		"ssl_sni_hostname":  i.SSLSNIHostname,
	})
}

// nullEmptyStrings rewrites the given keys of a JSON object to null when the
// corresponding field is set to "". In a form body the API treats an empty
// string as null, but in a JSON body it validates the empty string instead
// (e.g. it rejects an empty share_key), so this keeps "" meaning "unset" in
// both encodings.
func nullEmptyStrings(b []byte, fields map[string]*string) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	for key, v := range fields {
		if v != nil && *v == "" {
			m[key] = json.RawMessage("null")
		}
	}
	return json.Marshal(m)
}

// CreateBackend creates a new resource.
func (c *Client) CreateBackend(ctx context.Context, i *CreateBackendInput) (*Backend, error) {
	if i.ServiceID == "" {
		return nil, ErrMissingServiceID
	}
	if i.ServiceVersion == 0 {
		return nil, ErrMissingServiceVersion
	}

	path := ToSafeURL("service", i.ServiceID, "version", strconv.Itoa(i.ServiceVersion), "backend")

	// The API stores a form-encoded ssl_enable_pq_kex=false as null, so a
	// request that sets ssl_enable_pq_kex uses a JSON body. Every other create
	// stays form-encoded, as it was before ssl_enable_pq_kex was added.
	var resp *http.Response
	var err error
	if i.SSLEnablePQKEX != nil {
		resp, err = c.PostJSON(ctx, path, i, CreateRequestOptions())
	} else {
		resp, err = c.PostForm(ctx, path, i, CreateRequestOptions())
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var b *Backend
	if err := DecodeBodyMap(resp.Body, &b); err != nil {
		return nil, err
	}
	return b, nil
}

// GetBackendInput is used as input to the GetBackend function.
type GetBackendInput struct {
	// Name is the name of the backend to fetch (required).
	Name string
	// ServiceID is the ID of the service (required).
	ServiceID string
	// ServiceVersion is the specific configuration version (required).
	ServiceVersion int
}

// GetBackend retrieves the specified resource.
func (c *Client) GetBackend(ctx context.Context, i *GetBackendInput) (*Backend, error) {
	if i.Name == "" {
		return nil, ErrMissingName
	}
	if i.ServiceID == "" {
		return nil, ErrMissingServiceID
	}
	if i.ServiceVersion == 0 {
		return nil, ErrMissingServiceVersion
	}

	path := ToSafeURL("service", i.ServiceID, "version", strconv.Itoa(i.ServiceVersion), "backend", i.Name)

	resp, err := c.Get(ctx, path, CreateRequestOptions())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var b *Backend
	if err := DecodeBodyMap(resp.Body, &b); err != nil {
		return nil, err
	}
	return b, nil
}

// UpdateBackendInput is used as input to the UpdateBackend function.
type UpdateBackendInput struct {
	// Address is a hostname, IPv4, or IPv6 address for the backend.
	Address *string `json:"address,omitempty" url:"address,omitempty"`
	// AutoLoadbalance is whether or not this backend should be automatically load balanced.
	AutoLoadbalance *Compatibool `json:"auto_loadbalance,omitempty" url:"auto_loadbalance,omitempty"`
	// BetweenBytesTimeout is the maximum duration in milliseconds that Fastly will wait while receiving no data on a download from a backend.
	BetweenBytesTimeout *int `json:"between_bytes_timeout,omitempty" url:"between_bytes_timeout,omitempty"`
	// Comment is a freeform descriptive note.
	Comment *string `json:"comment,omitempty" url:"comment,omitempty"`
	// ConnectTimeout is the maximum duration in milliseconds to wait for a connection to this backend to be established.
	ConnectTimeout *int `json:"connect_timeout,omitempty" url:"connect_timeout,omitempty"`
	// ErrorThreshold is the number of errors to allow before the Backend is marked as down.
	ErrorThreshold *int `json:"error_threshold,omitempty" url:"error_threshold,omitempty"`
	// FirstByteTimeout is how long to wait for the first bytes in milliseconds.
	FirstByteTimeout *int `json:"first_byte_timeout,omitempty" url:"first_byte_timeout,omitempty"`
	// HealthCheck is the name of the healthcheck to use with this backend.
	HealthCheck *string `json:"healthcheck,omitempty" url:"healthcheck,omitempty"`
	// IAMExternalID is the external ID used by the IAM provider.
	IAMExternalID *string `json:"iam_external_id,omitempty" url:"iam_external_id,omitempty"`
	// IAMProduct is the product element used in the IAM signature.
	IAMProduct *string `json:"iam_product,omitempty" url:"iam_product,omitempty"`
	// IAMRegion is the region used in the IAM signature and for endpoint selection.
	IAMRegion *string `json:"iam_region,omitempty" url:"iam_region,omitempty"`
	// IAMRole is the fully-qualified role name provided by the IAM provider.
	IAMRole *string `json:"iam_role,omitempty" url:"iam_role,omitempty"`
	// IAMVendor is the label which identifies the storage vendor.
	IAMVendor *string `json:"iam_vendor,omitempty" url:"iam_vendor,omitempty"`
	// KeepAliveTime is how long in seconds to keep a persistent connection to the backend between requests.
	KeepAliveTime *int `json:"keepalive_time,omitempty" url:"keepalive_time,omitempty"`
	// MaxConn is the maximum number of concurrent connections this backend will accept.
	MaxConn *int `json:"max_conn,omitempty" url:"max_conn,omitempty"`
	// MaxUse is the maximum number of times an HTTP keepalive connection can be used. `0` is unlimited.
	MaxUse *int `json:"max_use,omitempty" url:"max_use,omitempty"`
	// MaxLifetime is the upper bound in milliseconds for how long an HTTP keepalive connection can be open before it is no longer used. `0` is unlimited.
	MaxLifetime *int `json:"max_lifetime,omitempty" url:"max_lifetime,omitempty"`
	// MaxTLSVersion is the maximum allowed TLS version on SSL connections to this backend.
	MaxTLSVersion *string `json:"max_tls_version,omitempty" url:"max_tls_version,omitempty"`
	// MinTLSVersion is the minimum allowed TLS version on SSL connections to this backend.
	MinTLSVersion *string `json:"min_tls_version,omitempty" url:"min_tls_version,omitempty"`
	// Name is the name of the backend to update (required).
	Name string `json:"-" url:"-"`
	// NewName is the new name for the resource.
	NewName *string `json:"name,omitempty" url:"name,omitempty"`
	// OverrideHost is, if set, will replace the client-supplied HTTP Host header on connections to this backend.
	OverrideHost *string `json:"override_host,omitempty" url:"override_host,omitempty"`
	// Port is the port on which the backend server is listening for connections from Fastly.
	Port *int `json:"port,omitempty" url:"port,omitempty"`
	// PreferIPv6 indicates whether IPv6 results should be preferred when DNS is used to obtain addresses for the backend.
	PreferIPv6 *Compatibool `json:"prefer_ipv6,omitempty" url:"prefer_ipv6,omitempty"`
	// RequestCondition is the name of a Condition, which if satisfied, will select this backend during a request.
	RequestCondition *string `json:"request_condition,omitempty" url:"request_condition,omitempty"`
	// ShareKey is a value that when shared across backends will enable those backends to share the same health check.
	ShareKey *string `json:"share_key,omitempty" url:"share_key,omitempty"`
	// SSLCACert is a CA certificate attached to origin.
	SSLCACert *string `json:"ssl_ca_cert,omitempty" url:"ssl_ca_cert,omitempty"`
	// SSLCertHostname is an overrides ssl_hostname, but only for cert verification.
	SSLCertHostname *string `json:"ssl_cert_hostname,omitempty" url:"ssl_cert_hostname,omitempty"`
	// SSLCheckCert forces being strict on checking SSL certs.
	SSLCheckCert *Compatibool `json:"ssl_check_cert,omitempty" url:"ssl_check_cert,omitempty"`
	// SSLCiphers is a list of OpenSSL ciphers to support for connections to this origin.
	SSLCiphers *string `json:"ssl_ciphers,omitempty" url:"ssl_ciphers,omitempty"`
	// SSLClientCert is a client certificate attached to origin.
	SSLClientCert *string `json:"ssl_client_cert,omitempty" url:"ssl_client_cert,omitempty"`
	// SSLClientKey is a client key attached to origin.
	SSLClientKey *string `json:"ssl_client_key,omitempty" url:"ssl_client_key,omitempty"`
	// SSLEnablePQKEX enables post-quantum key exchange for TLS connections to
	// this backend. Use NullValue[bool]() (or ToNullable with a nil *bool) to
	// reset it to null.
	SSLEnablePQKEX *Nullable[bool] `json:"ssl_enable_pq_kex,omitempty" url:"ssl_enable_pq_kex,omitempty"`
	// SSLSNIHostname overrides ssl_hostname, but only for SNI in the handshake. Does not affect cert validation at all.
	SSLSNIHostname *string `json:"ssl_sni_hostname,omitempty" url:"ssl_sni_hostname,omitempty"`
	// ServiceID is the ID of the service (required).
	ServiceID string `json:"-" url:"-"`
	// ServiceVersion is the specific configuration version (required).
	ServiceVersion int `json:"-" url:"-"`
	// Shield is an identifier of the POP to use as a shield.
	Shield *string `json:"shield,omitempty" url:"shield,omitempty"`
	// TCPKeepAliveEnable is whether to enable TCP keepalives to this backend.
	TCPKeepAliveEnable *bool `json:"tcp_keepalive_enable,omitempty" url:"tcp_keepalive_enable,omitempty"`
	// TCPKeepAliveIntvl is how long to wait between each TCP keepalive probe sent to this backend.
	TCPKeepAliveIntvl *int `json:"tcp_keepalive_interval,omitempty" url:"tcp_keepalive_interval,omitempty"`
	// TCPKeepAliveProbes is how many unacknowledged TCP keepalive probes to send to this backend before it's considered dead.
	TCPKeepAliveProbes *int `json:"tcp_keepalive_probes,omitempty" url:"tcp_keepalive_probes,omitempty"`
	// TCPKeepAliveTime is how long to wait after the last sent data before sending TCP keepalive probes.
	TCPKeepAliveTime *int `json:"tcp_keepalive_time,omitempty" url:"tcp_keepalive_time,omitempty"`
	// UseSSL indicates whether or not to require TLS for connections to this backend.
	UseSSL *Compatibool `json:"use_ssl,omitempty" url:"use_ssl,omitempty"`
	// Weight is the weight used to load balance this backend against others.
	Weight *int `json:"weight,omitempty" url:"weight,omitempty"`
}

// MarshalJSON implements the json.Marshaler interface.
//
// UpdateBackend only sends a JSON body when SSLEnablePQKEX is reset to null.
// Clearable string fields set to "" are sent as null (see nullEmptyStrings).
func (i UpdateBackendInput) MarshalJSON() ([]byte, error) {
	type alias UpdateBackendInput
	b, err := json.Marshal(alias(i))
	if err != nil {
		return nil, err
	}

	return nullEmptyStrings(b, map[string]*string{
		"healthcheck":       i.HealthCheck,
		"iam_external_id":   i.IAMExternalID,
		"iam_product":       i.IAMProduct,
		"iam_region":        i.IAMRegion,
		"iam_role":          i.IAMRole,
		"iam_vendor":        i.IAMVendor,
		"max_tls_version":   i.MaxTLSVersion,
		"min_tls_version":   i.MinTLSVersion,
		"override_host":     i.OverrideHost,
		"request_condition": i.RequestCondition,
		"share_key":         i.ShareKey,
		"shield":            i.Shield,
		"ssl_ca_cert":       i.SSLCACert,
		"ssl_cert_hostname": i.SSLCertHostname,
		"ssl_ciphers":       i.SSLCiphers,
		"ssl_client_cert":   i.SSLClientCert,
		"ssl_client_key":    i.SSLClientKey,
		"ssl_sni_hostname":  i.SSLSNIHostname,
	})
}

// UpdateBackend updates the specified resource.
func (c *Client) UpdateBackend(ctx context.Context, i *UpdateBackendInput) (*Backend, error) {
	if i.Name == "" {
		return nil, ErrMissingName
	}
	if i.ServiceID == "" {
		return nil, ErrMissingServiceID
	}
	if i.ServiceVersion == 0 {
		return nil, ErrMissingServiceVersion
	}

	path := ToSafeURL("service", i.ServiceID, "version", strconv.Itoa(i.ServiceVersion), "backend", i.Name)

	// The API does not interpret an empty form value as null for
	// ssl_enable_pq_kex, so resetting it to null requires a JSON body.
	// Every other update stays form-encoded, as it was before
	// ssl_enable_pq_kex was added. See UpdateBackendInput.MarshalJSON for
	// how empty strings are handled in the JSON body.
	var resp *http.Response
	var err error
	if i.SSLEnablePQKEX != nil && i.SSLEnablePQKEX.value == nil {
		resp, err = c.PutJSON(ctx, path, i, CreateRequestOptions())
	} else {
		resp, err = c.PutForm(ctx, path, i, CreateRequestOptions())
	}
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var b *Backend
	if err := DecodeBodyMap(resp.Body, &b); err != nil {
		return nil, err
	}
	return b, nil
}

// DeleteBackendInput is the input parameter to DeleteBackend.
type DeleteBackendInput struct {
	// Name is the name of the backend to delete (required).
	Name string
	// ServiceID is the ID of the service (required).
	ServiceID string
	// ServiceVersion is the specific configuration version (required).
	ServiceVersion int
}

// DeleteBackend deletes the specified resource.
func (c *Client) DeleteBackend(ctx context.Context, i *DeleteBackendInput) error {
	if i.Name == "" {
		return ErrMissingName
	}
	if i.ServiceID == "" {
		return ErrMissingServiceID
	}
	if i.ServiceVersion == 0 {
		return ErrMissingServiceVersion
	}

	path := ToSafeURL("service", i.ServiceID, "version", strconv.Itoa(i.ServiceVersion), "backend", i.Name)

	resp, err := c.Delete(ctx, path, CreateRequestOptions())
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var r *statusResp
	if err := DecodeBodyMap(resp.Body, &r); err != nil {
		return err
	}
	if !r.Ok() {
		return fmt.Errorf("not ok")
	}
	return nil
}
