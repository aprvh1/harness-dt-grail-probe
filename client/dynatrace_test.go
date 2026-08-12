package client

import "testing"

func TestExtractScalarValue(t *testing.T) {
	tests := []struct {
		name    string
		record  map[string]interface{}
		want    string
		wantErr bool
	}{
		{
			name:   "string status",
			record: map[string]interface{}{"status": "SUCCESS"},
			want:   "SUCCESS",
		},
		{
			name:   "float metric",
			record: map[string]interface{}{"metric_val": 42.5},
			want:   "42.50",
		},
		{
			name:   "array averaged over non-null points",
			record: map[string]interface{}{"metric_val": []interface{}{10.0, 20.0, nil, 30.0}},
			want:   "20.00",
		},
		{
			name:    "array with only nulls",
			record:  map[string]interface{}{"metric_val": []interface{}{nil, nil}},
			wantErr: true,
		},
		{
			name:    "only dimension keys",
			record:  map[string]interface{}{"dt.service.name": "svc", "timeframe": "x"},
			wantErr: true,
		},
		{
			name:   "dimensions ignored, scalar returned",
			record: map[string]interface{}{"dt.host.name": "host-1", "metric_val": 3.0},
			want:   "3.00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extractScalarValue(tt.record)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got value %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
