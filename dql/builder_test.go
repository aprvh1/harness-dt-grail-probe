package dql

import (
	"strings"
	"testing"
)

// clearEnv resets every env var BuildQuery reads, so each case starts clean.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"CHECK_TYPE", "ENTITY_NAME", "ENTITY_ID", "SLO_ID",
		"TIMEFRAME_LOOKBACK", "CUSTOM_DQL",
	} {
		t.Setenv(k, "")
	}
}

func TestBuildQuery(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantSub []string // substrings the generated query must contain
		wantErr string   // if set, BuildQuery must error and contain this substring
	}{
		{
			name:    "response_time uses avg and ms conversion",
			env:     map[string]string{"CHECK_TYPE": "RESPONSE_TIME", "ENTITY_NAME": "svc"},
			wantSub: []string{"avg(dt.service.request.response_time)", "| fieldsAdd metric_val = arrayAvg(metric_val) / 1000", `| filter dt.service.name == "svc"`},
		},
		{
			name:    "failure_rate query shape",
			env:     map[string]string{"CHECK_TYPE": "FAILURE_RATE"},
			wantSub: []string{"avg(dt.service.request.failure_rate)"},
		},
		{
			name:    "host_cpu query shape",
			env:     map[string]string{"CHECK_TYPE": "HOST_CPU"},
			wantSub: []string{"avg(dt.host.cpu.usage)", "by: { dt.entity.host, dt.host.name }"},
		},
		{
			name:    "host_memory query shape",
			env:     map[string]string{"CHECK_TYPE": "HOST_MEMORY"},
			wantSub: []string{"avg(dt.host.memory.usage)"},
		},
		{
			name:    "entity id preferred over name",
			env:     map[string]string{"CHECK_TYPE": "RESPONSE_TIME", "ENTITY_NAME": "svc", "ENTITY_ID": "SERVICE-123"},
			wantSub: []string{`| filter dt.entity.service == "SERVICE-123"`},
		},
		{
			name:    "no entity yields no filter clause (multi-record path)",
			env:     map[string]string{"CHECK_TYPE": "RESPONSE_TIME"},
			wantSub: []string{"by: { dt.entity.service, dt.service.name }  |"},
		},
		{
			name:    "custom lookback is honored",
			env:     map[string]string{"CHECK_TYPE": "RESPONSE_TIME", "TIMEFRAME_LOOKBACK": "1h"},
			wantSub: []string{"from: now()-1h"},
		},
		{
			name:    "slo_status requires SLO_ID",
			env:     map[string]string{"CHECK_TYPE": "SLO_STATUS"},
			wantErr: "SLO_ID is required",
		},
		{
			name:    "slo_status query shape",
			env:     map[string]string{"CHECK_TYPE": "SLO_STATUS", "SLO_ID": "slo-1"},
			wantSub: []string{`fetch dt.slo | filter id == "slo-1" | fields status`},
		},
		{
			name:    "custom_dql requires CUSTOM_DQL",
			env:     map[string]string{"CHECK_TYPE": "CUSTOM_DQL"},
			wantErr: "CUSTOM_DQL is required",
		},
		{
			name:    "custom_dql passthrough",
			env:     map[string]string{"CHECK_TYPE": "CUSTOM_DQL", "CUSTOM_DQL": "fetch logs | limit 1"},
			wantSub: []string{"fetch logs | limit 1"},
		},
		{
			name:    "unknown check type",
			env:     map[string]string{"CHECK_TYPE": "BOGUS"},
			wantErr: "unsupported CHECK_TYPE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			got, err := BuildQuery()

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got query %q", tt.wantErr, got)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			for _, sub := range tt.wantSub {
				if !strings.Contains(got, sub) {
					t.Fatalf("query missing %q\n  full query: %s", sub, got)
				}
			}
		})
	}
}
