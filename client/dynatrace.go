package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

const (
	defaultTimeoutMS = 10000
	// httpGraceMS is added to the Grail query timeout so the HTTP client waits
	// a little longer than the server before giving up on the round trip.
	httpGraceMS = 5000
)

type queryPayload struct {
	Query                      string `json:"query"`
	RequestTimeoutMilliseconds int    `json:"requestTimeoutMilliseconds"`
}

type grailResponse struct {
	State  string `json:"state"`
	Result struct {
		Records []map[string]interface{} `json:"records"`
	} `json:"result"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// ExecuteQuery runs a DQL query against the Grail query:execute endpoint and
// returns a single scalar value extracted from the first record.
func ExecuteQuery(tenantURL, token, query string) (string, error) {
	endpoint := fmt.Sprintf("%s/platform/storage/query/v1/query:execute", tenantURL)

	timeoutMS := defaultTimeoutMS
	if val := os.Getenv("REQUEST_TIMEOUT_MS"); val != "" {
		if parsed, err := strconv.Atoi(val); err == nil {
			timeoutMS = parsed
		}
	}

	body, err := json.Marshal(queryPayload{
		Query:                      query,
		RequestTimeoutMilliseconds: timeoutMS,
	})
	if err != nil {
		return "", fmt.Errorf("encode request payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	httpClient := &http.Client{Timeout: time.Duration(timeoutMS+httpGraceMS) * time.Millisecond}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Dynatrace API returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var parsed grailResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("parse JSON response: %w", err)
	}

	if parsed.Error != nil {
		return "", fmt.Errorf("grail query error [%d]: %s", parsed.Error.Code, parsed.Error.Message)
	}

	if len(parsed.Result.Records) == 0 {
		return "", fmt.Errorf("query succeeded but returned 0 records (verify entity filter and timeframe)")
	}

	return extractScalarValue(parsed.Result.Records[0])
}

// dimensionKeys are grouping/metadata fields that never hold the scalar metric.
var dimensionKeys = map[string]bool{
	"timeframe":         true,
	"interval":          true,
	"dt.entity.service": true,
	"dt.service.name":   true,
	"dt.entity.host":    true,
	"dt.host.name":      true,
}

// extractScalarValue pulls a single value out of a Grail record, ignoring
// grouping/metadata dimensions. Arrays are averaged over their non-null points.
func extractScalarValue(record map[string]interface{}) (string, error) {
	for key, val := range record {
		if dimensionKeys[key] {
			continue
		}

		switch v := val.(type) {
		case string:
			return v, nil
		case float64:
			return fmt.Sprintf("%.2f", v), nil
		case []interface{}:
			var sum float64
			var count int
			for _, item := range v {
				if num, ok := item.(float64); ok {
					sum += num
					count++
				}
			}
			if count == 0 {
				return "", fmt.Errorf("metric returned array with no non-null data points")
			}
			return fmt.Sprintf("%.2f", sum/float64(count)), nil
		}
	}

	return "", fmt.Errorf("failed to extract scalar value from record")
}
