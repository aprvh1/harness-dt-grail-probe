package dql

import (
	"fmt"
	"os"
)

// metricSpec describes an avg-timeseries-by-entity metric query. The check
// types below all share the same query shape and differ only in the metric
// selector, the entity field pair, and an optional post-processing pipe.
type metricSpec struct {
	selector    string // Grail metric key, e.g. dt.service.request.response_time
	nameField   string // display-name dimension, e.g. dt.service.name
	idField     string // entity-id dimension, e.g. dt.entity.service
	postProcess string // trailing pipe appended after the filter (may be empty)
}

var metricSpecs = map[string]metricSpec{
	// RESPONSE_TIME post-processes the series into a scalar with arrayAvg and
	// converts microseconds to milliseconds (/ 1000). The value must be a pure
	// aggregation in the timeseries clause, so the "/" is applied afterwards to
	// a scalar — the "/" operator rejects a raw series array.
	"RESPONSE_TIME": {"dt.service.request.response_time", "dt.service.name", "dt.entity.service", " | fieldsAdd metric_val = arrayAvg(metric_val) / 1000"},
	"FAILURE_RATE":  {"dt.service.request.failure_rate", "dt.service.name", "dt.entity.service", ""},
	"HOST_CPU":      {"dt.host.cpu.usage", "dt.host.name", "dt.entity.host", ""},
	"HOST_MEMORY":   {"dt.host.memory.usage", "dt.host.name", "dt.entity.host", ""},
}

// BuildQuery constructs the appropriate DQL string based on environment inputs.
// Metric check types always use the avg aggregation.
func BuildQuery() (string, error) {
	checkType := os.Getenv("CHECK_TYPE")
	entityName := os.Getenv("ENTITY_NAME")
	entityID := os.Getenv("ENTITY_ID")

	lookback := os.Getenv("TIMEFRAME_LOOKBACK")
	if lookback == "" {
		lookback = "10m"
	}

	if spec, ok := metricSpecs[checkType]; ok {
		filter := buildFilter(spec.nameField, spec.idField, entityName, entityID)
		return fmt.Sprintf("timeseries metric_val = avg(%s), from: now()-%s, by: { %s, %s } %s%s",
			spec.selector, lookback, spec.idField, spec.nameField, filter, spec.postProcess), nil
	}

	switch checkType {
	case "SLO_STATUS":
		sloID := os.Getenv("SLO_ID")
		if sloID == "" {
			return "", fmt.Errorf("SLO_ID is required for SLO_STATUS check")
		}
		return fmt.Sprintf("fetch dt.slo | filter id == \"%s\" | fields status", sloID), nil

	case "CUSTOM_DQL":
		custom := os.Getenv("CUSTOM_DQL")
		if custom == "" {
			return "", fmt.Errorf("CUSTOM_DQL is required for CUSTOM_DQL check")
		}
		return custom, nil

	default:
		return "", fmt.Errorf("unsupported CHECK_TYPE: %q", checkType)
	}
}

// buildFilter returns a DQL filter clause, preferring the entity ID over the
// display name when both are provided. It returns an empty string when neither
// is set.
func buildFilter(nameField, idField, nameVal, idVal string) string {
	if idVal != "" {
		return fmt.Sprintf("| filter %s == \"%s\"", idField, idVal)
	}
	if nameVal != "" {
		return fmt.Sprintf("| filter %s == \"%s\"", nameField, nameVal)
	}
	return ""
}
