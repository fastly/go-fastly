package fastly

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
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
	if ub.ShareKey == nil || *ub.ShareKey != "sharedkey" {
		t.Errorf("bad share_key: %v", ub.ShareKey) // not set in this update, so this verifies it is unchanged
	}

	// NOTE: The following test validates empty values ARE sent: "" is sent as
	// null to clear OverrideHost and ShareKey, and Port is sent as 0.
	Record(t, "backends/compute/update_allow_empty_values", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestComputeServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend-compute",
			OverrideHost:   new(""),
			Port:           new(0),
			ShareKey:       new(""),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if ub.OverrideHost != nil {
		t.Errorf("bad override_host: %q", *ub.OverrideHost) // set to "www.example.com" in update, so this verifies "" clears it
	}
	if *ub.Port != 0 {
		t.Errorf("bad port: %d", *ub.Port)
	}
	if ub.ShareKey != nil {
		t.Errorf("bad share_key: %q", *ub.ShareKey) // set to "sharedkey" in update, so this verifies "" clears it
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
			// These validate that empty strings are omitted from the JSON body
			// (the API rejects some of them, e.g. share_key).
			HealthCheck:      new(""),
			RequestCondition: new(""),
			Shield:           new(""),
			SSLEnablePQKEX:   new(false),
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
		t.Errorf("bad ssl_enable_pq_kex: nil") // verifies false is stored as false, not null
	} else if *b.SSLEnablePQKEX {
		t.Errorf("bad ssl_enable_pq_kex: %t", *b.SSLEnablePQKEX)
	}
	if b.Shield != nil {
		t.Errorf("bad shield: %q", *b.Shield)
	}
	if b.HealthCheck != nil {
		t.Errorf("bad healthcheck: %q", *b.HealthCheck)
	}
	if b.RequestCondition == nil || *b.RequestCondition != "" {
		t.Errorf("bad request_condition: %v", b.RequestCondition) // the API defaults request_condition to ""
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
			SSLEnablePQKEX: NewNullable(true),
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
	} else if !*ub.SSLEnablePQKEX {
		t.Errorf("bad ssl_enable_pq_kex: %t", *ub.SSLEnablePQKEX) // set to false on create, so this verifies the update to true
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

	// NOTE: The following test validates that updating an unrelated field does
	// not change share_key. It reads the backend back to verify the value the
	// API stored, not just the update response.
	Record(t, "backends/update_unrelated_field", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
			Weight:         new(50),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if ub.Weight == nil || *ub.Weight != 50 {
		t.Errorf("bad weight: %v", ub.Weight)
	}
	Record(t, "backends/get_after_unrelated_update", func(c *Client) {
		nb, err = c.GetBackend(context.TODO(), &GetBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if nb.ShareKey == nil || *nb.ShareKey != "sharedkey" {
		t.Errorf("bad share_key: %v", nb.ShareKey) // set to "sharedkey" in update and not sent here, so this verifies it is unchanged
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
	if ub.ShareKey == nil || *ub.ShareKey != "sharedkey" {
		t.Errorf("bad share_key: %v", ub.ShareKey) // not set in this update, so this verifies it is unchanged
	}

	// NOTE: The following test validates empty values ARE sent: "" is sent as
	// null to clear OverrideHost and ShareKey, and Port is sent as 0.
	Record(t, "backends/update_allow_empty_values", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
			OverrideHost:   new(""),
			Port:           new(0),
			ShareKey:       new(""),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if ub.OverrideHost != nil {
		t.Errorf("bad override_host: %q", *ub.OverrideHost) // set to "www.example.com" in update, so this verifies "" clears it
	}
	if *ub.Port != 0 {
		t.Errorf("bad port: %d", *ub.Port)
	}
	if ub.ShareKey != nil {
		t.Errorf("bad share_key: %q", *ub.ShareKey) // set to "sharedkey" in update, so this verifies "" clears it
	}

	// NOTE: The following steps validate that "" clears every clearable string
	// field that can be set without creating other resources. Healthcheck,
	// shield, request_condition and the certificate fields need a
	// healthcheck, POP, condition or certificate, so they are covered by
	// TestPrepareBackendInput_stringFields instead.
	Record(t, "backends/update_set_clearable_fields", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:       TestDeliveryServiceID,
			ServiceVersion:  *tv.Number,
			Name:            "new-test-backend",
			Comment:         new("test comment"),
			MaxTLSVersion:   new("1.3"),
			MinTLSVersion:   new("1.2"),
			OverrideHost:    new("www.example.com"),
			ShareKey:        new("sharedkey"),
			SSLCertHostname: new("cert-hostname.com"),
			SSLCiphers:      new("HIGH"),
			SSLSNIHostname:  new("ssl-hostname-updated.com"),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, v := range map[string]*string{
		"comment":           ub.Comment,
		"iam_external_id":   ub.IAMExternalID,
		"iam_product":       ub.IAMProduct,
		"iam_region":        ub.IAMRegion,
		"iam_role":          ub.IAMRole,
		"iam_vendor":        ub.IAMVendor,
		"max_tls_version":   ub.MaxTLSVersion,
		"min_tls_version":   ub.MinTLSVersion,
		"override_host":     ub.OverrideHost,
		"share_key":         ub.ShareKey,
		"ssl_cert_hostname": ub.SSLCertHostname,
		"ssl_ciphers":       ub.SSLCiphers,
		"ssl_sni_hostname":  ub.SSLSNIHostname,
	} {
		if v == nil || *v == "" {
			t.Errorf("bad %s: expected a value before clearing, got %v", name, v)
		}
	}

	Record(t, "backends/update_clear_clearable_fields", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:        TestDeliveryServiceID,
			ServiceVersion:   *tv.Number,
			Name:             "new-test-backend",
			Comment:          new(""),
			IAMExternalID:    new(""),
			IAMProduct:       new(""),
			IAMRegion:        new(""),
			IAMRole:          new(""),
			IAMVendor:        new(""),
			MaxTLSVersion:    new(""),
			MinTLSVersion:    new(""),
			OverrideHost:     new(""),
			RequestCondition: new(""),
			ShareKey:         new(""),
			SSLCertHostname:  new(""),
			SSLCiphers:       new(""),
			SSLSNIHostname:   new(""),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	// Nullable fields are cleared to null.
	for name, v := range map[string]*string{
		"iam_external_id":   ub.IAMExternalID,
		"iam_product":       ub.IAMProduct,
		"iam_region":        ub.IAMRegion,
		"iam_role":          ub.IAMRole,
		"iam_vendor":        ub.IAMVendor,
		"max_tls_version":   ub.MaxTLSVersion,
		"min_tls_version":   ub.MinTLSVersion,
		"override_host":     ub.OverrideHost,
		"share_key":         ub.ShareKey,
		"ssl_cert_hostname": ub.SSLCertHostname,
		"ssl_ciphers":       ub.SSLCiphers,
		"ssl_sni_hostname":  ub.SSLSNIHostname,
	} {
		if v != nil {
			t.Errorf("bad %s: expected null, got %q", name, *v)
		}
	}
	// Comment and RequestCondition are stored as "".
	if ub.Comment == nil || *ub.Comment != "" {
		t.Errorf("bad comment: %v", ub.Comment)
	}
	if ub.RequestCondition == nil || *ub.RequestCondition != "" {
		t.Errorf("bad request_condition: %v", ub.RequestCondition)
	}

	Record(t, "backends/update_disable_ssl_enable_pq_kex", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
			SSLEnablePQKEX: NewNullable(false),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if ub.SSLEnablePQKEX == nil || *ub.SSLEnablePQKEX {
		t.Errorf("bad ssl_enable_pq_kex: %v", ub.SSLEnablePQKEX) // true before this step, so this verifies the update to false
	}

	// NOTE: The following test validates SSLEnablePQKEX can be reset to null.
	Record(t, "backends/update_null_ssl_enable_pq_kex", func(c *Client) {
		ub, err = c.UpdateBackend(context.TODO(), &UpdateBackendInput{
			ServiceID:      TestDeliveryServiceID,
			ServiceVersion: *tv.Number,
			Name:           "new-test-backend",
			SSLEnablePQKEX: NullValue[bool](),
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	if ub.SSLEnablePQKEX != nil {
		t.Errorf("bad ssl_enable_pq_kex: %t", *ub.SSLEnablePQKEX) // false before this step, so this verifies false -> null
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

func TestOmitEmptyStrings(t *testing.T) {
	t.Parallel()

	in := UpdateBackendInput{
		Comment:      new(""),
		OverrideHost: new("example.com"),
		ShareKey:     new(""),
	}
	omitEmptyStrings(&in.Comment, &in.OverrideHost, &in.ShareKey, &in.Shield)

	if in.Comment != nil {
		t.Errorf("expected comment to be nil, got %q", *in.Comment)
	}
	if in.OverrideHost == nil || *in.OverrideHost != "example.com" {
		t.Errorf("expected override_host to be unchanged, got %v", in.OverrideHost)
	}
	if in.ShareKey != nil {
		t.Errorf("expected share_key to be nil, got %q", *in.ShareKey)
	}
	if in.Shield != nil {
		t.Errorf("expected shield to stay nil, got %q", *in.Shield)
	}
}

func TestUpdateBackendInput_unsetShareKey(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		shareKey *string
		want     any
		present  bool
	}{
		// An update that does not set ShareKey must not send share_key,
		// otherwise it clears the share_key of any backend that is updated.
		{name: "unset is omitted", shareKey: nil, present: false},
		{name: "empty string is sent as null", shareKey: new(""), want: nil, present: true},
		{name: "value is sent as is", shareKey: new("abc"), want: "abc", present: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			b, err := json.Marshal(prepareUpdateBackendInput(&UpdateBackendInput{
				Name:           "backend",
				ServiceID:      "service",
				ServiceVersion: 1,
				ShareKey:       tt.shareKey,
				Weight:         new(50),
			}))
			if err != nil {
				t.Fatal(err)
			}

			var got map[string]any
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			v, ok := got["share_key"]
			if ok != tt.present {
				t.Fatalf("expected share_key present=%t, got %s", tt.present, b)
			}
			if ok && v != tt.want {
				t.Errorf("expected share_key %v, got %v in %s", tt.want, v, b)
			}
			if got["weight"] != float64(50) {
				t.Errorf("expected weight 50, got %s", b)
			}
		})
	}
}

// TestPrepareBackendInput_stringFields checks every *string field on the
// create and update inputs for nil, "" and non-empty values. Every update
// field must have an entry in updateEmpty, so a new field fails here until
// its "" handling is decided.
func TestPrepareBackendInput_stringFields(t *testing.T) {
	t.Parallel()

	const (
		omit  = "omit"  // "" is left out of the body
		null  = "null"  // "" is sent as null (clears the field)
		empty = "empty" // "" is sent as ""
	)

	// updateEmpty is how "" is sent on update, per JSON key. These follow the
	// nullable properties in the API spec for backends.
	updateEmpty := map[string]string{
		"address":           omit,
		"comment":           empty,
		"healthcheck":       null,
		"iam_external_id":   null,
		"iam_product":       null,
		"iam_region":        null,
		"iam_role":          null,
		"iam_vendor":        null,
		"max_tls_version":   null,
		"min_tls_version":   null,
		"name":              omit,
		"override_host":     null,
		"request_condition": empty,
		"share_key":         null,
		"shield":            null,
		"ssl_ca_cert":       null,
		"ssl_cert_hostname": null,
		"ssl_ciphers":       null,
		"ssl_client_cert":   null,
		"ssl_client_key":    null,
		"ssl_sni_hostname":  null,
	}

	operations := []struct {
		name string
		typ  reflect.Type
		// body returns the JSON body sent for an input with field set to v.
		body func(field string, v *string) any
		// emptyAs returns how "" is sent for the given JSON key.
		emptyAs func(t *testing.T, key string) string
	}{
		{
			name: "create",
			typ:  reflect.TypeFor[CreateBackendInput](),
			body: func(field string, v *string) any {
				var in CreateBackendInput
				reflect.ValueOf(&in).Elem().FieldByName(field).Set(reflect.ValueOf(v))
				return prepareCreateBackendInput(&in)
			},
			emptyAs: func(*testing.T, string) string { return omit },
		},
		{
			name: "update",
			typ:  reflect.TypeFor[UpdateBackendInput](),
			body: func(field string, v *string) any {
				var in UpdateBackendInput
				reflect.ValueOf(&in).Elem().FieldByName(field).Set(reflect.ValueOf(v))
				return prepareUpdateBackendInput(&in)
			},
			emptyAs: func(t *testing.T, key string) string {
				v, ok := updateEmpty[key]
				if !ok {
					t.Fatalf("no entry in updateEmpty for %q", key)
				}
				return v
			},
		},
	}

	stringPtr := reflect.TypeFor[*string]()

	for _, op := range operations {
		for f := range op.typ.Fields() {
			if f.Type != stringPtr {
				continue
			}
			key, _, _ := strings.Cut(f.Tag.Get("json"), ",")

			t.Run(op.name+"/"+f.Name, func(t *testing.T) {
				t.Parallel()

				var emptyWant any
				emptyPresent := true
				switch op.emptyAs(t, key) {
				case omit:
					emptyPresent = false
				case null:
					emptyWant = nil
				case empty:
					emptyWant = ""
				}

				tests := []struct {
					name    string
					value   *string
					present bool
					want    any
				}{
					{name: "nil", value: nil, present: false},
					{name: "empty", value: new(""), present: emptyPresent, want: emptyWant},
					{name: "non-empty", value: new("value"), present: true, want: "value"},
				}

				for _, tt := range tests {
					b, err := json.Marshal(op.body(f.Name, tt.value))
					if err != nil {
						t.Fatal(err)
					}
					var got map[string]any
					if err := json.Unmarshal(b, &got); err != nil {
						t.Fatal(err)
					}

					v, ok := got[key]
					if ok != tt.present {
						t.Errorf("%s: expected %q present=%t, got %s", tt.name, key, tt.present, b)
						continue
					}
					if ok && v != tt.want {
						t.Errorf("%s: expected %q to be %#v, got %#v", tt.name, key, tt.want, v)
					}
					if len(got) > 1 || (len(got) == 1 && !ok) {
						t.Errorf("%s: expected only %q in the body, got %s", tt.name, key, b)
					}
				}
			})
		}
	}
}
