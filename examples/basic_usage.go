// Package examples demonstrates basic usage of the headview network package.
//
// This example shows how to use the headview library programmatically
// to analyze HTTP request timing and resource sizes.
package main

import (
	"fmt"
	"log"

	"headview/network"
	"headview/output"
)

func main() {
	// Create an HTTP client
	client := network.CreateHTTPClient()

	// Example 1: Basic timing analysis
	fmt.Println("=== Timing Analysis ===")
	timeStats, responses, err := network.PerformGetRequest(client, "https://httpbin.org/get", false)
	if err != nil {
		log.Printf("Error performing request: %v", err)
		return
	}

	// Print results
	for i, resp := range responses {
		output.PrintResponseInfo(resp, timeStats.CommonTimings[i].DNSLookupTime > 0, false)
		if i < len(timeStats.CommonTimings) {
			output.PrintConnectionTiming(i+1, timeStats.CommonTimings[i])
		}
	}
	output.PrintCombinedTimingStats(timeStats)

	// Example 2: Resource size analysis
	fmt.Println("\n=== Resource Size Analysis ===")
	resources, err := network.PerformGetSize(client, "https://httpbin.org/html", 3)
	if err != nil {
		log.Printf("Error calculating size: %v", err)
		return
	}

	output.PrintResourceSizes(resources)

	// Example 3: JSON output
	fmt.Println("\n=== JSON Output ===")
	output.PrintTimingStatsJSON(timeStats, responses, false)
}
