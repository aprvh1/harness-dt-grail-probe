package main

import (
	"fmt"
	"log"
	"os"

	"dt-grail-probe/client"
	"dt-grail-probe/dql"
)

func main() {
	// Keep stdout clean for Harness; all diagnostics go to stderr.
	log.SetOutput(os.Stderr)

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
	log.Printf("[INFO] executing DQL query: %s", query)

	result, err := client.ExecuteQuery(tenantURL, token, query)
	if err != nil {
		log.Printf("[ERROR] execution failed: %v", err)
		os.Exit(1)
	}
	log.Printf("[INFO] metric result: %s", result)

	// Output ONLY the final scalar value to stdout.
	fmt.Print(result)
}
