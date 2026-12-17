package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHTTPClientBundleFetchAnd304(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer icfg_pat_123" {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"status":401,"title":"Unauthorized","detail":"missing or invalid PAT"}`))
			return
		}

		if r.URL.Path == "/api/v1/runtime/bundle" {
			if r.Header.Get("If-None-Match") == `"sha256:abc"` {
				w.Header().Set("ETag", `"sha256:abc"`)
				w.WriteHeader(http.StatusNotModified)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("ETag", `"sha256:abc"`)
			_, _ = w.Write([]byte(`{"data":{"project_slug":"core-banking","service_slug":"payment-service","environment_slug":"uat","etag":"sha256:abc","version_vector":{"config_version":15,"resource_versions":{"payments-db":2},"secret_versions":{"DB_PASSWORD":1}},"flat_env":{"LOG_LEVEL":"info","DB_PASSWORD":"pw"}}}`))
			return
		}

		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL, "icfg_pat_123", 2*time.Second)

	bundle, notModified, err := c.FetchRuntimeBundle(context.Background(), "core-banking", "payment-service", "uat", true, "")
	if err != nil || notModified || bundle == nil {
		t.Fatalf("expected bundle on initial fetch, notModified=%v err=%v", notModified, err)
	}
	if bundle.ETag != "sha256:abc" || bundle.FlatEnv["DB_PASSWORD"] != "pw" {
		t.Fatalf("unexpected bundle: %+v", bundle)
	}

	bundle304, notModified304, err := c.FetchRuntimeBundle(context.Background(), "core-banking", "payment-service", "uat", true, "sha256:abc")
	if err != nil || !notModified304 || bundle304 != nil {
		t.Fatalf("expected 304 Not Modified, got notModified=%v bundle=%v err=%v", notModified304, bundle304, err)
	}

	badClient := NewHTTPClient(srv.URL, "bad-token", 2*time.Second)
	_, _, err = badClient.FetchRuntimeBundle(context.Background(), "core-banking", "payment-service", "uat", false, "")
	var prob *ProblemError
	if !errors.As(err, &prob) || prob.Status != 401 {
		t.Fatalf("expected RFC 9457 ProblemError 401, got %v", err)
	}
}

func TestHTTPClientHeartbeatAndDeregister(t *testing.T) {
	var seenHeartbeat HeartbeatPayload
	var seenDeregister DeregisterPayload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/telemetry/heartbeat":
			if err := json.NewDecoder(r.Body).Decode(&seenHeartbeat); err != nil {
				t.Fatalf("decode heartbeat: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"instance_id":"cli-1","drift_status":"IN_SYNC","drift_reasons":[],"latest_etag":"sha256:abc","reload_required":false}}`))
		case "/api/v1/telemetry/deregister":
			if err := json.NewDecoder(r.Body).Decode(&seenDeregister); err != nil {
				t.Fatalf("decode deregister: %v", err)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.URL, "icfg_pat_123", 2*time.Second)

	resp, err := c.SendHeartbeat(context.Background(), HeartbeatPayload{
		Project:             "core-banking",
		Service:             "payment-service",
		Environment:         "uat",
		InstanceID:          "cli-1",
		ClientType:          "CLI",
		ActiveConfigVersion: 15,
	})
	if err != nil || resp.DriftStatus != "IN_SYNC" || seenHeartbeat.ClientType != "CLI" {
		t.Fatalf("unexpected heartbeat result: resp=%+v seen=%+v err=%v", resp, seenHeartbeat, err)
	}

	if err := c.DeregisterInstance(context.Background(), DeregisterPayload{
		Project:     "core-banking",
		Service:     "payment-service",
		Environment: "uat",
		InstanceID:  "cli-1",
	}); err != nil {
		t.Fatalf("DeregisterInstance: %v", err)
	}
	if seenDeregister.InstanceID != "cli-1" {
		t.Fatalf("expected deregister instance_id=cli-1, got %+v", seenDeregister)
	}
}
