package main

import (
	"context"
	"log"
	"os"

	"cloud.google.com/go/bigquery"
)

// TestResult defines the struct for your objects
type TestResult struct {
	ID                       int64    `json:"id"`
	UserAgent                string   `json:"user_agent"`
	ConfigName               string   `json:"config"`
	BuildCost                string   `json:"build_cost"`
	ChildBuildList           []string `json:"test_runner_list"`
	NumberOfChildTestRunners int64
	Duration                 int64 `json:"duration"`
	ChildTestRunnerDuration  int64
	Day                      int64
	Hour                     int64
}

func processMainQuery(ctx context.Context, client *bigquery.Client, mainQuery string) []*TestResult {

	log.Println(".............***************................")
	log.Printf("Executing main query to find all CTP runs...\n")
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

	log.Printf("Total number of CTP runs found:%d\n", len(results))

	totalChildTestRunners := 0
	for _, config := range results {
		if config.ChildBuildList == nil || len(config.ChildBuildList) == 0 {
			continue
		}
		totalChildTestRunners = totalChildTestRunners + len(config.ChildBuildList)
	}
	log.Printf("Total number of child builders (not all may be test runners):%d\n", totalChildTestRunners)
	return results
}

func main() {

	suschConfig := fetchConfigs()

	invetigateSuschConfigs(suschConfig)

	ctx := context.Background()

	// get bq client
	client := creatBQClient(ctx)

	// Execute main query and get results
	results := processMainQuery(ctx, client, mainQuery)

	invetigateCTPQueryResults(results)

	childRunnerDurationMap := fetchAllChildTestRunnersDuration(ctx, results, client)

	log.Printf("Total number of unique child test runners fetched: %d\n", len(childRunnerDurationMap))

	// Evaluate each config's cost based on child test runners duration
	updateChildTestRunnerDurationForCTPRuns(results, childRunnerDurationMap)

	writeCSV(results)
	// normalizedCostMap := normalizeCostMap(costMap)

	// // scheduleSlice := prepareWeekSlice(normalizedCostMap, suschConfig)
	// // for _, val := range scheduleSlice {
	// // 	log.Printf("%d", val)
	// // }
	// results = nil
}
