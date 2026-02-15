package main

import "testing"

func TestRetryStormDetection(t *testing.T) {
	topo := Topology{Services: []ServiceConfig{
		{Name: "gateway", Retries: 3, Timeout: "30s", Calls: []string{"orders"}},
		{Name: "orders", Retries: 4, Timeout: "10s", Calls: []string{}},
	}}
	risks := Analyze(topo)
	found := false
	for _, r := range risks {
		if r.Rule == "RETRY_STORM" && r.Severity == "CRITICAL" {
			found = true
		}
	}
	if !found {
		t.Error("expected RETRY_STORM critical risk for 3x4=12 amplification")
	}
}

func TestTimeoutMismatchDetection(t *testing.T) {
	topo := Topology{Services: []ServiceConfig{
		{Name: "api", Retries: 1, Timeout: "5s", Calls: []string{"backend"}},
		{Name: "backend", Retries: 3, PerTryTimeout: "3s", Calls: []string{}},
	}}
	risks := Analyze(topo)
	found := false
	for _, r := range risks {
		if r.Rule == "TIMEOUT_MISMATCH" && r.Severity == "CRITICAL" {
			found = true
		}
	}
	if !found {
		t.Error("expected TIMEOUT_MISMATCH: api 5s < backend 3*3s=9s")
	}
}

func TestMissingCircuitBreaker(t *testing.T) {
	topo := Topology{Services: []ServiceConfig{
		{Name: "svc-a", Retries: 3, CircuitBreaker: false, Calls: []string{}},
	}}
	risks := Analyze(topo)
	found := false
	for _, r := range risks {
		if r.Rule == "MISSING_CIRCUIT_BREAKER" && r.Severity == "WARNING" {
			found = true
		}
	}
	if !found {
		t.Error("expected MISSING_CIRCUIT_BREAKER warning")
	}
}

func TestHealthyConfigNoCritical(t *testing.T) {
	topo := Topology{Services: []ServiceConfig{
		{Name: "api", Retries: 2, Timeout: "10s", CircuitBreaker: true, Calls: []string{"db"}},
		{Name: "db", Retries: 1, PerTryTimeout: "2s", CircuitBreaker: true, Calls: []string{}},
	}}
	risks := Analyze(topo)
	for _, r := range risks {
		if r.Severity == "CRITICAL" {
			t.Errorf("unexpected critical risk: %s — %s", r.Rule, r.Message)
		}
	}
}

func TestParseDurationMs(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"5s", 5000},
		{"500ms", 500},
		{"30s", 30000},
		{"", 0},
	}
	for _, c := range cases {
		got := parseDurationMs(c.in)
		if got != c.want {
			t.Errorf("parseDurationMs(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}
