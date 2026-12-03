package fastly

import (
	"context"
	"errors"
	"testing"
)

func TestClient_Backends_Compute(t *testing.T) {
	t.Parallel()

	var err error
	var tv *Version
	Record(t, "backends/compute/version", func(c *Client) {
		tv = testVersionCompute(t, c)
	})

	// Create
	var b *Backend
	Record(t, "backends/compute/create", func(c *Client) {
		b, err = c.CreateBackend(context.TODO(), &CreateBackendInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
			Name:           new("test-backend-compute"),
			Address:        new("integ-test.go-fastly.com"),
			ConnectTimeout: new(1500),
			MaxUse:         new(100),
			MaxLifetime:    new(60000),
			OverrideHost:   new("origin.example.com"),
			SSLCheckCert:   new(Compatibool(false)),
			SSLCiphers:     new("DHE-RSA-AES256-SHA:DHE-RSA-CAMELLIA256-SHA:AES256-GCM-SHA384"),
			SSLSNIHostname: new("ssl-hostname.com"),
			SSLEnablePQKEX: new(true),
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	// Ensure deleted
	defer func() {
		Record(t, "backends/compute/cleanup", func(c *Client) {
			_ = c.DeleteBackend(context.TODO(), &DeleteBackendInput{
				ServiceID:      TestComputeServiceID,
				ServiceVersion: *tv.Number,
				Name:           "test-backend-compute",
			})

			_ = c.DeleteBackend(context.TODO(), &DeleteBackendInput{
				ServiceID:      TestComputeServiceID,
				ServiceVersion: *tv.Number,
				Name:           "new-test-backend-compute",
			})
		})
	}()

	if *b.Name != "test-backend-compute" {
		t.Errorf("bad name: %q", *b.Name)
	}
	if *b.Address != "integ-test.go-fastly.com" {
		t.Errorf("bad address: %q", *b.Address)
	}
	if *b.Port != 80 {
		t.Errorf("bad port: %d", *b.Port)
	}
	if *b.ConnectTimeout != 1500 {
		t.Errorf("bad connect_timeout: %d", *b.ConnectTimeout)
	}
	if *b.MaxUse != 100 {
		t.Errorf("bad max_use: %d", *b.MaxUse)
	}
	if *b.MaxLifetime != 60000 {
		t.Errorf("bad max_lifetime: %d", *b.MaxLifetime)
	}
	if *b.OverrideHost != "origin.example.com" {
		t.Errorf("bad override_host: %q", *b.OverrideHost)
	}
	if b.ShareKey != nil {
		t.Errorf("bad share_key: %s", *b.ShareKey)
	}
	if *b.SSLCheckCert {
		t.Errorf("bad ssl_check_cert: %t", *b.SSLCheckCert) // API defaults to true and we want to allow setting false
	}
	if *b.SSLSNIHostname != "ssl-hostname.com" {
		t.Errorf("bad ssl_sni_hostname: %q", *b.SSLSNIHostname)
	}
	if b.SSLEnablePQKEX == nil {
		t.Errorf("bad ssl_enable_pq_kex: nil")
	} else if !*b.SSLEnablePQKEX {
		t.Errorf("bad ssl_enable_pq_kex: %t", *b.SSLEnablePQKEX) // API defaults to false and we want to allow setting to true
	}

	// List
	var bs []*Backend
	Record(t, "backends/compute/list", func(c *Client) {
		bs, err = c.ListBackends(context.TODO(), &ListBackendsInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bs) < 1 {
		t.Errorf("bad backends: %v", bs)
	}

	// Get
	var nb *Backend
	Record(t, "backends/compute/get", func(c *Client) {
		nb, err = c.GetBackend(context.TODO(), &GetBackendInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
			Name:           "test-backend-compute",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if *b.Name != *nb.Name {
		t.Errorf("bad name: %q (%q)", *b.Name, *nb.Name)
	}
	if *b.Address != *nb.Address {
		t.Errorf("bad address: %q (%q)", *b.Address, *nb.Address)
	}
	if *b.Port != *nb.Port {
		t.Errorf("bad port: %d (%d)", *b.Port, *nb.Port)
	}
	if *b.ConnectTimeout != *nb.ConnectTimeout {
		t.Errorf("bad connect_timeout: %d (%d)", *b.ConnectTimeout, *nb.ConnectTimeout)
	}
	if *b.OverrideHost != *nb.OverrideHost {
		t.Errorf("bad override_host: %q (%q)", *b.OverrideHost, *nb.OverrideHost)
	}

	// Update
	var ub *Backend
	Record(t, "backends/compute/update", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
			Name:           "test-backend-compute",
			NewName:        new("new-test-backend-compute"),
			MaxUse:         new(200),
			MaxLifetime:    new(120000),
			OverrideHost:   new("www.example.com"),
			Port:           new(1234),
			PreferIPv6:     new(Compatibool(true)),
			ShareKey:       new("sharedkey"),
			SSLCiphers:     new("HIGH"),
			SSLCheckCert:   new(Compatibool(false)),
			SSLSNIHostname: new("ssl-hostname-updated.com"),
			SSLEnablePQKEX: NewNullable(false),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if *ub.Name != "new-test-backend-compute" {
		t.Errorf("bad name: %q", *ub.Name)
	}
	if *ub.MaxUse != 200 {
		t.Errorf("bad max_use: %d", *ub.MaxUse)
	}
	if *ub.MaxLifetime != 120000 {
		t.Errorf("bad max_lifetime: %d", *ub.MaxLifetime)
	}
	if *ub.OverrideHost != "www.example.com" {
		t.Errorf("bad override_host: %q", *ub.OverrideHost)
	}
	if *ub.Port != 1234 {
		t.Errorf("bad port: %d", *ub.Port)
	}
	if !*ub.PreferIPv6 {
		t.Errorf("bad prefer_ipv6: %t", *ub.PreferIPv6) // API defaults to false and we want to allow setting to true
	}
	if *ub.ShareKey == "" || *ub.ShareKey != "sharedkey" {
		t.Errorf("bad share_key: %s", *ub.ShareKey)
	}
	if *ub.SSLCheckCert {
		t.Errorf("bad ssl_check_cert: %t", *ub.SSLCheckCert)
	}
	if *ub.SSLSNIHostname != "ssl-hostname-updated.com" {
		t.Errorf("bad ssl_sni_hostname: %q", *ub.SSLSNIHostname)
	}
	if ub.SSLEnablePQKEX == nil {
		t.Errorf("bad ssl_enable_pq_kex: nil")
	} else if *ub.SSLEnablePQKEX {
		t.Errorf("bad ssl_enable_pq_kex: %t", *ub.SSLEnablePQKEX) // set to true on create, so this verifies the update to false
	}

	// NOTE: The following test validates empty values are NOT sent.
	Record(t, "backends/compute/update_ignore_empty_values", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend-compute",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if *ub.OverrideHost != "www.example.com" {
		t.Errorf("bad override_host: %q", *ub.OverrideHost)
	}
	if *ub.Port != 1234 {
		t.Errorf("bad port: %d", *ub.Port)
	}

	// NOTE: The following test validates empty values ARE sent.
	//
	// e.g. Although OverrideHost and Port are set to the type's zero values, and
	// the UpdateBackendInput struct fields set omitempty, they're pointer types
	// and so the JSON unmarshal recognises that empty values are allowed.
	Record(t, "backends/compute/update_allow_empty_values", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend-compute",
			OverrideHost:   new(""),
			Port:           new(0),
			SSLEnablePQKEX: NullValue[bool](),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if ub.OverrideHost != nil {
		t.Errorf("bad override_host: %q", *ub.OverrideHost)
	}
	if *ub.Port != 0 {
		t.Errorf("bad port: %d", *ub.Port)
	}
	if ub.SSLEnablePQKEX != nil {
		t.Errorf("bad ssl_enable_pq_kex: %t", *ub.SSLEnablePQKEX)
	}

	// Delete
	Record(t, "backends/compute/delete", func(c *Client) {
		err = c.DeleteBackend(context.TODO(), &DeleteBackendInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend-compute",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestClient_Backends_CDN(t *testing.T) {
	t.Parallel()

	var err error
	var tv *Version
	Record(t, "backends/version", func(c *Client) {
		tv = testVersion(t, c)
	})

	// Create
	var b *Backend
	Record(t, "backends/create", func(c *Client) {
		b, err = c.CreateBackend(context.TODO(), &CreateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           new("test-backend"),
			Address:        new("integ-test.go-fastly.com"),
			ConnectTimeout: new(1500),
			MaxUse:         new(100),
			MaxLifetime:    new(60000),
			OverrideHost:   new("origin.example.com"),
			SSLCheckCert:   new(Compatibool(false)),
			SSLCiphers:     new("DHE-RSA-AES256-SHA:DHE-RSA-CAMELLIA256-SHA:AES256-GCM-SHA384"),
			SSLSNIHostname: new("ssl-hostname.com"),
			SSLEnablePQKEX: new(true),
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	// Ensure deleted
	defer func() {
		Record(t, "backends/cleanup", func(c *Client) {
			_ = c.DeleteBackend(context.TODO(), &DeleteBackendInput{
				ServiceID:      TestDeliveryServiceID,
				ServiceVersion: *tv.Number,
				Name:           "test-backend",
			})

			_ = c.DeleteBackend(context.TODO(), &DeleteBackendInput{
				ServiceID:      TestDeliveryServiceID,
				ServiceVersion: *tv.Number,
				Name:           "new-test-backend",
			})
		})
	}()

	if *b.Name != "test-backend" {
		t.Errorf("bad name: %q", *b.Name)
	}
	if *b.Address != "integ-test.go-fastly.com" {
		t.Errorf("bad address: %q", *b.Address)
	}
	if *b.Port != 80 {
		t.Errorf("bad port: %d", *b.Port)
	}
	if *b.ConnectTimeout != 1500 {
		t.Errorf("bad connect_timeout: %d", *b.ConnectTimeout)
	}
	if *b.MaxUse != 100 {
		t.Errorf("bad max_use: %d", *b.MaxUse)
	}
	if *b.MaxLifetime != 60000 {
		t.Errorf("bad max_lifetime: %d", *b.MaxLifetime)
	}
	if *b.OverrideHost != "origin.example.com" {
		t.Errorf("bad override_host: %q", *b.OverrideHost)
	}
	if b.ShareKey != nil {
		t.Errorf("bad share_key: %s", *b.ShareKey)
	}
	if *b.SSLCheckCert {
		t.Errorf("bad ssl_check_cert: %t", *b.SSLCheckCert) // API defaults to true and we want to allow setting false
	}
	if *b.SSLSNIHostname != "ssl-hostname.com" {
		t.Errorf("bad ssl_sni_hostname: %q", *b.SSLSNIHostname)
	}
	if b.SSLEnablePQKEX == nil {
		t.Errorf("bad ssl_enable_pq_kex: nil")
	} else if !*b.SSLEnablePQKEX {
		t.Errorf("bad ssl_enable_pq_kex: %t", *b.SSLEnablePQKEX) // API defaults to false and we want to allow setting to true
	}

	// List
	var bs []*Backend
	Record(t, "backends/list", func(c *Client) {
		bs, err = c.ListBackends(context.TODO(), &ListBackendsInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(bs) < 1 {
		t.Errorf("bad backends: %v", bs)
	}

	// Get
	var nb *Backend
	Record(t, "backends/get", func(c *Client) {
		nb, err = c.GetBackend(context.TODO(), &GetBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "test-backend",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if *b.Name != *nb.Name {
		t.Errorf("bad name: %q (%q)", *b.Name, *nb.Name)
	}
	if *b.Address != *nb.Address {
		t.Errorf("bad address: %q (%q)", *b.Address, *nb.Address)
	}
	if *b.Port != *nb.Port {
		t.Errorf("bad port: %d (%d)", *b.Port, *nb.Port)
	}
	if *b.ConnectTimeout != *nb.ConnectTimeout {
		t.Errorf("bad connect_timeout: %d (%d)", *b.ConnectTimeout, *nb.ConnectTimeout)
	}
	if *b.OverrideHost != *nb.OverrideHost {
		t.Errorf("bad override_host: %q (%q)", *b.OverrideHost, *nb.OverrideHost)
	}

	// Update
	var ub *Backend
	Record(t, "backends/update", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "test-backend",
			NewName:        new("new-test-backend"),
			MaxUse:         new(200),
			MaxLifetime:    new(120000),
			OverrideHost:   new("www.example.com"),
			Port:           new(1234),
			PreferIPv6:     new(Compatibool(true)),
			ShareKey:       new("sharedkey"),
			SSLCiphers:     new("HIGH"),
			SSLCheckCert:   new(Compatibool(false)),
			SSLSNIHostname: new("ssl-hostname-updated.com"),
			SSLEnablePQKEX: NewNullable(false),
			IAMExternalID:  new("aws-external-id"),
			IAMProduct:     new("aws-s3"),
			IAMRegion:      new("us-east-1"),
			IAMRole:        new("tester"),
			IAMVendor:      new("aws"),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if *ub.Name != "new-test-backend" {
		t.Errorf("bad name: %q", *ub.Name)
	}
	if *ub.MaxUse != 200 {
		t.Errorf("bad max_use: %d", *ub.MaxUse)
	}
	if *ub.MaxLifetime != 120000 {
		t.Errorf("bad max_lifetime: %d", *ub.MaxLifetime)
	}
	if *ub.OverrideHost != "www.example.com" {
		t.Errorf("bad override_host: %q", *ub.OverrideHost)
	}
	if *ub.Port != 1234 {
		t.Errorf("bad port: %d", *ub.Port)
	}
	if !*ub.PreferIPv6 {
		t.Errorf("bad prefer_ipv6: %t", *ub.PreferIPv6) // API defaults to false and we want to allow setting to true
	}
	if *ub.ShareKey == "" || *ub.ShareKey != "sharedkey" {
		t.Errorf("bad share_key: %s", *ub.ShareKey)
	}
	if *ub.SSLCheckCert {
		t.Errorf("bad ssl_check_cert: %t", *ub.SSLCheckCert)
	}
	if *ub.SSLSNIHostname != "ssl-hostname-updated.com" {
		t.Errorf("bad ssl_sni_hostname: %q", *ub.SSLSNIHostname)
	}
	if ub.SSLEnablePQKEX == nil {
		t.Errorf("bad ssl_enable_pq_kex: nil")
	} else if *ub.SSLEnablePQKEX {
		t.Errorf("bad ssl_enable_pq_kex: %t", *ub.SSLEnablePQKEX) // set to true on create, so this verifies the update to false
	}
	if ub.IAMExternalID == nil {
		t.Errorf("bad iam_external_id: nil")
	} else if *ub.IAMExternalID != "aws-external-id" {
		t.Errorf("bad iam_external_id: %q", *ub.IAMExternalID)
	}
	if ub.IAMProduct == nil {
		t.Errorf("bad iam_product: nil")
	} else if *ub.IAMProduct != "aws-s3" {
		t.Errorf("bad iam_product: %q", *ub.IAMProduct)
	}
	if ub.IAMRegion == nil {
		t.Errorf("bad iam_region: nil")
	} else if *ub.IAMRegion != "us-east-1" {
		t.Errorf("bad iam_region: %q", *ub.IAMRegion)
	}
	if ub.IAMRole == nil {
		t.Errorf("bad iam_role: nil")
	} else if *ub.IAMRole != "tester" {
		t.Errorf("bad iam_role: %q", *ub.IAMRole)
	}
	if ub.IAMVendor == nil {
		t.Errorf("bad iam_vendor: nil")
	} else if *ub.IAMVendor != "aws" {
		t.Errorf("bad iam_vendor: %q", *ub.IAMVendor)
	}

	// NOTE: The following test validates empty values are NOT sent.
	Record(t, "backends/update_ignore_empty_values", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if *ub.OverrideHost != "www.example.com" {
		t.Errorf("bad override_host: %q", *ub.OverrideHost)
	}
	if *ub.Port != 1234 {
		t.Errorf("bad port: %d", *ub.Port)
	}

	// NOTE: The following test validates empty values ARE sent.
	//
	// e.g. Although OverrideHost and Port are set to the type's zero values, and
	// the UpdateBackendInput struct fields set omitempty, they're pointer types
	// and so the JSON unmarshal recognises that empty values are allowed.
	Record(t, "backends/update_allow_empty_values", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
			OverrideHost:   new(""),
			Port:           new(0),
			SSLEnablePQKEX: NullValue[bool](),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if ub.OverrideHost != nil {
		t.Errorf("bad override_host: %q", *ub.OverrideHost)
	}
	if *ub.Port != 0 {
		t.Errorf("bad port: %d", *ub.Port)
	}
	if ub.SSLEnablePQKEX != nil {
		t.Errorf("bad ssl_enable_pq_kex: %t", *ub.SSLEnablePQKEX)
	}

	// Delete
	Record(t, "backends/delete", func(c *Client) {
		err = c.DeleteBackend(context.TODO(), &DeleteBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestClient_ListBackends_validation(t *testing.T) {
	var err error
	_, err = TestClient.ListBackends(context.TODO(), &ListBackendsInput{
		ServiceID: "",
	})
	if !errors.Is(err, ErrMissingServiceID) {
		t.Errorf("bad error: %s", err)
	}

	_, err = TestClient.ListBackends(context.TODO(), &ListBackendsInput{
		ServiceID:      "foo",
		ServiceVersion: 0,
	})
	if !errors.Is(err, ErrMissingServiceVersion) {
		t.Errorf("bad error: %s", err)
	}
}

func TestClient_CreateBackend_validation(t *testing.T) {
	var err error
	_, err = TestClient.CreateBackend(context.TODO(), &CreateBackendInput{
		ServiceID: "",
	})
	if !errors.Is(err, ErrMissingServiceID) {
		t.Errorf("bad error: %s", err)
	}

	_, err = TestClient.CreateBackend(context.TODO(), &CreateBackendInput{
		ServiceID:      "foo",
		ServiceVersion: 0,
	})
	if !errors.Is(err, ErrMissingServiceVersion) {
		t.Errorf("bad error: %s", err)
	}
}

func TestClient_GetBackend_validation(t *testing.T) {
	var err error

	_, err = TestClient.GetBackend(context.TODO(), &GetBackendInput{
		ServiceID:      "foo",
		ServiceVersion: 1,
	})
	if !errors.Is(err, ErrMissingName) {
		t.Errorf("bad error: %s", err)
	}

	_, err = TestClient.GetBackend(context.TODO(), &GetBackendInput{
		Name:           "test",
		ServiceVersion: 1,
	})
	if !errors.Is(err, ErrMissingServiceID) {
		t.Errorf("bad error: %s", err)
	}

	_, err = TestClient.GetBackend(context.TODO(), &GetBackendInput{
		Name:      "test",
		ServiceID: "foo",
	})
	if !errors.Is(err, ErrMissingServiceVersion) {
		t.Errorf("bad error: %s", err)
	}
}

func TestClient_UpdateBackend_validation(t *testing.T) {
	var err error

	_, err = TestClient.UpdateBackend(context.TODO(), &UpdateBackendInput{
		ServiceID:      "foo",
		ServiceVersion: 1,
	})
	if !errors.Is(err, ErrMissingName) {
		t.Errorf("bad error: %s", err)
	}

	_, err = TestClient.UpdateBackend(context.TODO(), &UpdateBackendInput{
		Name:           "test",
		ServiceVersion: 1,
	})
	if !errors.Is(err, ErrMissingServiceID) {
		t.Errorf("bad error: %s", err)
	}

	_, err = TestClient.UpdateBackend(context.TODO(), &UpdateBackendInput{
		Name:      "test",
		ServiceID: "foo",
	})
	if !errors.Is(err, ErrMissingServiceVersion) {
		t.Errorf("bad error: %s", err)
	}
}

func TestClient_DeleteBackend_validation(t *testing.T) {
	var err error

	err = TestClient.DeleteBackend(context.TODO(), &DeleteBackendInput{
		ServiceID:      "foo",
		ServiceVersion: 1,
	})
	if !errors.Is(err, ErrMissingName) {
		t.Errorf("bad error: %s", err)
	}

	err = TestClient.DeleteBackend(context.TODO(), &DeleteBackendInput{
		Name:           "test",
		ServiceVersion: 1,
	})
	if !errors.Is(err, ErrMissingServiceID) {
		t.Errorf("bad error: %s", err)
	}

	err = TestClient.DeleteBackend(context.TODO(), &DeleteBackendInput{
		Name:      "test",
		ServiceID: "foo",
	})
	if !errors.Is(err, ErrMissingServiceVersion) {
		t.Errorf("bad error: %s", err)
	}
}
