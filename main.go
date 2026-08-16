package main

import (
	"fmt"
	"log"
	"os"

	"dt-grail-probe/client"
	"dt-grail-probe/dql"
)

func main() {
	// Harness cmdProbe (source mode) captures the container's COMBINED stdout+stderr
	// as the "actual value", so any diagnostic line poisons the scalar the comparator
	// parses. On success we must emit ONLY the scalar; INFO logs are opt-in via
	// PROBE_DEBUG. Errors still go to stderr + non-zero exit (probe fails loud).
	log.SetOutput(os.Stderr)
	debug := os.Getenv("PROBE_DEBUG") != ""

	tenantURL := os.Getenv("DT_TENANT_URL")
	token := os.Getenv("DT_PLATFORM_TOKEN")
	if tenantURL == "" || token == "" {
		log.Println("[ERROR] DT_TENANT_URL and DT_PLATFORM_TOKEN must be set")
		os.Exit(1)
	}

	query, err := dql.BuildQuery()
	if err != nil {
		log.Printf("[ERROR] query construction failed: %v", err)
		os.Exit(1)
	}
	if debug {
		log.Printf("[INFO] executing DQL query: %s", query)
	}

	result, err := client.ExecuteQuery(tenantURL, token, query)
	if err != nil {
		log.Printf("[ERROR] execution failed: %v", err)
		os.Exit(1)
	}
	if debug {
		log.Printf("[INFO] metric result: %s", result)
	}

	// Output ONLY the final scalar value to stdout.
	fmt.Print(result)
}
