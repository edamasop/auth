package config

import "testing"

func TestLoadUsesTempoEndpointWhenUnset(t *testing.T) {
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "")

	if got := Load().TracingEndpoint; got != defaultTracingEndpoint {
		t.Fatalf("TracingEndpoint = %q, want %q", got, defaultTracingEndpoint)
	}
}

func TestLoadUsesConfiguredTempoEndpoint(t *testing.T) {
	const endpoint = "http://tempo.internal:4317"
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", endpoint)

	if got := Load().TracingEndpoint; got != endpoint {
		t.Fatalf("TracingEndpoint = %q, want %q", got, endpoint)
	}
}
