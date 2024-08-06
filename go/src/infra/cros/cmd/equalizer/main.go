package main

import (
	"context"
	"fmt"
	sb "infra/cros/cmd/kron/subcommands"
	"log"
	"os"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/hardcoded/chromeinfra"
)

// TestResult defines the struct for your objects
type TestResult struct {
	ID                      int64    `json:"id"`
	UserAgent               string   `json:"user_agent"`
	ConfigName              string   `json:"config"`
	BuildCost               string   `json:"build_cost"`
	TestRunnerList          []string `json:"test_runner_list"`
	Duration                int64    `json:"duration"`
	ChildTestRunnerDuration int64
	Day                     int64
	Hour                    int64
}

func processMainQuery(ctx context.Context, client *bigquery.Client, mainQuery string) []TestResult {
	it, err := queryBigQuery(ctx, client, mainQuery)
	if err != nil {
		log.Println("Error querying BigQuery:", err)
		os.Exit(1)
	}
	results, err := processMainQueryResult(it)
	if err != nil {
		log.Println("Error processing results:", err)
		os.Exit(1)
	}

	log.Printf("Total number of rows for main query:%d\n", len(results))

	totalChildTestRunners := 0
	for _, config := range results {
		if config.TestRunnerList == nil || len(config.TestRunnerList) == 0 {
			continue
		}
		totalChildTestRunners = totalChildTestRunners + len(config.TestRunnerList)
	}
	log.Printf("Total number of child test runners:%d\n", totalChildTestRunners)
	return results
}

func main() {

	// Fetch susch configs
	_, suschConfig, err := sb.FetchConfigs("", "", &auth.Options{chromeinfra.DefaultAuthOptions()})
	if err != nil {
		fmt.Println("Error while parsing configs")
	}

	invetigateSuschConfigs(suschConfig)

	// ctx := context.Background()

	// // get bq client
	// client := creatBQClient(ctx)

	// // Execute main query and get results
	// results := processMainQuery(ctx, client, mainQuery)

	// // childRunnerDurationMap := fetchAllChildTestRunnersDuration(ctx, results, client)

	// // // Evaluate each config's cost based on child test runners duration
	// // costMap := fetchCostMapForConfigs(results, childRunnerDurationMap)

	// // normalizedCostMap := normalizeCostMap(costMap)

	// // scheduleSlice := prepareWeekSlice(normalizedCostMap, suschConfig)
	// // for _, val := range scheduleSlice {
	// // 	log.Printf("%d", val)
	// // }
	// results = nil
}
