package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"infra/cros/cmd/kron/common"
	"infra/cros/cmd/kron/configparser"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"sync"

	"cloud.google.com/go/bigquery"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/api/gerrit"
	"go.chromium.org/luci/hardcoded/chromeinfra"
	"google.golang.org/api/iterator"
)

// Record record is record
type Record struct {
	Duration int
	Day      int
	Hour     int
	Config   string
}

func fetchConfigs() *configparser.SuiteSchedulerConfigs {
	opts := chromeinfra.DefaultAuthOptions()
	// Introduce gerrit scopes for accessing the config files
	gerritScopes := []string{
		gerrit.OAuthScope,
		auth.OAuthScopeEmail,
		auth.OAuthScopeIAM,
		// This scope is needed to access an internal repo. It does not mean
		// that the user is authenticated but it is the scope that is needed.
		"https://www.googleapis.com/auth/gerritcodereview",
	}
	opts.Scopes = append(opts.Scopes, gerritScopes...)

	authenticator := auth.NewAuthenticator(context.Background(), auth.SilentLogin, opts)
	_, err := authenticator.Client()
	if err != nil {
		common.Stderr.Println("please run kron auth-login")
		os.Exit(1)
	}
	// Fetch susch configs
	labConfigs, err := configparser.FetchLabConfigs("", &opts)
	if err != nil {
		return nil
	}

	schedulerConfigs, err := configparser.FetchSchedulerConfigs("", labConfigs, &opts)
	if err != nil {
		return nil
	}
	return schedulerConfigs
}

// Function to run BigQuery query and get results
func queryBigQuery(ctx context.Context, client *bigquery.Client, query string) (*bigquery.RowIterator, error) {

	// log.Println(query)
	q := client.Query(query)
	it, err := q.Read(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %v", err)
	}
	return it, nil
}

func processMainQueryResult(it *bigquery.RowIterator) ([]*TestResult, error) {
	var results []*TestResult
	for {
		var row []bigquery.Value
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate results: %v", err)
		}
		// log.Println(row)
		// log.Println("*************")
		// Check for null values and perform type assertions
		userAgent, ok1 := row[0].(string)
		if !ok1 && row[0] != nil {
			return nil, fmt.Errorf("userAgent data type assertion failed")
		}

		config, ok2 := row[1].(string)
		if !ok2 && row[1] != nil {
			return nil, fmt.Errorf("config data type assertion failed")
		}

		buildCost, ok3 := row[2].(string)
		if !ok3 && row[2] != nil {
			return nil, fmt.Errorf("buildCost data type assertion failed")
		}

		childBuildListStr, ok4 := row[3].(string)
		if !ok4 && row[3] != nil {
			return nil, fmt.Errorf("ChildBuildList data type assertion failed")
		}
		id, ok5 := row[4].(int64)
		if !ok5 && row[4] != nil {
			return nil, fmt.Errorf("id data type assertion failed")
		}
		duration, ok6 := row[5].(int64)
		if !ok6 && row[5] != nil {
			return nil, fmt.Errorf("duration data type assertion failed")
		}
		day, ok7 := row[6].(int64)
		if !ok7 && row[6] != nil {
			return nil, fmt.Errorf("duration data type assertion failed")
		}
		hour, ok8 := row[7].(int64)
		if !ok8 && row[7] != nil {
			return nil, fmt.Errorf("duration data type assertion failed")
		}

		// Handle null values appropriately
		var childBuildList []string
		if childBuildListStr != "" {
			if err := json.Unmarshal([]byte(childBuildListStr), &childBuildList); err != nil {
				return nil, fmt.Errorf("error parsing test runner list: %v", err)
			}
		}

		result := &TestResult{
			UserAgent:      userAgent,
			ConfigName:     config,
			BuildCost:      buildCost,
			ChildBuildList: childBuildList,
			ID:             id,
			Duration:       duration,
			Hour:           hour,
			Day:            day,
		}
		// log.Println(result.Config, result.ID, result.Duration)
		results = append(results, result)
	}

	return results, nil
}

// Function to parse the output and extract the "ran" duration
func parseOutput(output string) (string, error) {
	re := regexp.MustCompile(`ran for (\d+h\d+m\d+s)`)
	matches := re.FindStringSubmatch(output)
	if len(matches) < 2 {
		return "", fmt.Errorf("failed to find 'ran' duration in the output")
	}
	return matches[1], nil
}

// Function to execute a command and return its output
func executeCommand(command string, args ...string) (string, error) {
	cmd := exec.Command(command, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("command execution failed: %v", err)
	}
	return string(output), nil
}

func getBuild(buildID string) {
	command := "bb"
	args := []string{"get", buildID}

	output, err := executeCommand(command, args...)
	if err != nil {
		log.Println("Error:", err)
		return
	}

	log.Println("Command Output:\n", output)

	ranDuration, err := parseOutput(output)
	if err != nil {
		log.Println("Error parsing output:", err)
		return
	}

	log.Println("Ran Duration:", ranDuration)
}

func updateChildTestRunnerDurationForCTPRuns(results []*TestResult, childTestRunnerDurationMap map[string]int64) {
	// for each row in bigquery result which is config, duration,id, test runner list etc
	for _, result := range results {
		var sum int64
		totalChildTestRunners := 0
		if result.ChildBuildList == nil {
			// log.Printf("No child test runners for : go/bbid/%d\n", result.ID)
			continue
		}
		for _, childTestRunnerID := range result.ChildBuildList {
			if _, ok := childTestRunnerDurationMap[childTestRunnerID]; ok {
				sum = sum + childTestRunnerDurationMap[childTestRunnerID]
				totalChildTestRunners = totalChildTestRunners + 1
			}
		}
		result.ChildTestRunnerDuration = sum
		result.NumberOfChildTestRunners = int64(totalChildTestRunners)
	}
}

func creatBQClient(ctx context.Context) *bigquery.Client {
	client, err := bigquery.NewClient(ctx, "chromeos-bot")
	if err != nil {
		log.Println("Error creating BigQuery client:", err)
		os.Exit(1)
	}
	return client
}

func normalizeCostMap(costMap map[string][]TestResult) map[string]int64 {
	normalizedCostMap := make(map[string]int64)

	for configName, testResults := range costMap {
		var topValueOne int64
		var topValueTwo int64
		for _, testResult := range testResults {
			if topValueOne == 0 {
				topValueOne = testResult.ChildTestRunnerDuration
				continue
			}
			if topValueTwo == 0 {
				topValueTwo = testResult.ChildTestRunnerDuration
				continue
			}
			if testResult.ChildTestRunnerDuration > topValueOne {
				topValueTwo = topValueOne
				topValueOne = testResult.ChildTestRunnerDuration
				continue
			}
			if testResult.ChildTestRunnerDuration > topValueTwo {
				topValueTwo = testResult.ChildTestRunnerDuration
			}
		}
		avg := (topValueOne + topValueTwo) / 2
		normalizedCostMap[configName] = avg
		topValueOne = 0
		topValueTwo = 0
	}

	return normalizedCostMap
}

func prepareWeekSlicePerConfigSchedule(normalizedCostMap map[string]int64, suschConfig *configparser.SuiteSchedulerConfigs) []int64 {
	weekSlice := make([]int64, 8*24)
	for _, config := range suschConfig.FetchAllConfigs() {

		if _, ok := normalizedCostMap[config.GetAnalyticsName()]; !ok {
			log.Printf("Config %s missing in normalized CostMap\n", config.GetAnalyticsName())
		}
		switch config.GetLaunchCriteria().GetLaunchProfile() {
		case 1:
			for day := 0; day < 7; day++ {
				// assuming all builds
				hour := 10
				weekSlice[day*24+hour] = weekSlice[day*7+hour] + normalizedCostMap[config.GetAnalyticsName()]
			}
		}

	}
	return weekSlice
}

func prepareWeekSlicePerReceivedResult(result []TestResult) []int64 {
	weekSlice := make([]int64, 31*24)
	minDay := int64(32)
	for _, ctpConfig := range result {
		if ctpConfig.Day < minDay {
			minDay = ctpConfig.Day
		}
	}
	for _, ctpConfig := range result {
		weekSlice[(ctpConfig.Day-minDay)*24+ctpConfig.Hour] = weekSlice[(ctpConfig.Day-minDay)*24+ctpConfig.Hour] + ctpConfig.Duration
	}

	return weekSlice
}

// func fetchAllChildTestRunnersDuration(ctx context.Context, results []TestResult, client *bigquery.Client) map[string]int64 {
// 	log.Println(".............***************................")
// 	log.Println("Starting fetching all child runners duration...")
// 	childRunnerDurationMap := make(map[string]int64)
// 	counter := 0
// 	bbids := ""
// 	for _, config := range results {
// 		if config.ChildBuildList == nil || len(config.ChildBuildList) == 0 {
// 			// log.Printf("Nil test runner list\n")
// 			continue
// 		}
// 		for _, childTestRunnerID := range config.ChildBuildList {
// 			bbids = bbids + childTestRunnerID + ","
// 			counter = counter + 1
// 			if counter == 50000 {
// 				// remove ',' from appended string
// 				bbids = bbids[:len(bbids)-1]
// 				// execute query and get result iterator
// 				query := fmt.Sprintf(durationQuery, bbids)
// 				it, err := queryBigQuery(ctx, client, query)
// 				if err != nil {
// 					log.Println("Error querying BigQuery:", err)
// 					os.Exit(1)
// 				}
// 				appendToChildTestRunnerDurationMap(it, childRunnerDurationMap)
// 				counter = 0
// 				bbids = ""
// 				log.Printf("processed fetching 50000 child runners duration...")
// 			}
// 		}
// 	}
// 	if counter > 0 {
// 		// remove ',' from appended string
// 		bbids = bbids[:len(bbids)-1]
// 		// execute query and get result iterator
// 		query := fmt.Sprintf(durationQuery, bbids)
// 		it, err := queryBigQuery(ctx, client, query)
// 		if err != nil {
// 			log.Println("Error querying BigQuery:", err)
// 			os.Exit(1)
// 		}
// 		appendToChildTestRunnerDurationMap(it, childRunnerDurationMap)
// 		log.Printf("processed fetching remaining %d child runners duration...", counter)
// 	}
// 	return childRunnerDurationMap
// }

func fetchAllChildTestRunnersDuration(ctx context.Context, results []*TestResult, client *bigquery.Client) map[string]int64 {
	log.Println(".............***************................")
	log.Println("Starting fetching all child runners info...")

	childRunnerDurationMap := make(map[string]int64)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Create a semaphore with a limit of 10 concurrent queries
	sem := make(chan struct{}, 10)

	processBatch := func(bbids string, totalNumberOFQueryThreads int) {

		defer wg.Done()
		defer func() { <-sem }() // Release the semaphore slot
		query := fmt.Sprintf(durationQuery, bbids)
		it, err := queryBigQuery(ctx, client, query)
		if err != nil {
			log.Println("Error querying BigQuery:", err)
			os.Exit(1)
		}
		log.Printf("Batch number %d completed\n", totalNumberOFQueryThreads)

		mu.Lock()
		appendToChildTestRunnerDurationMap(it, childRunnerDurationMap)
		mu.Unlock()

	}

	batchSize := 50000
	counter := 0
	bbids := ""
	totalNumberOFQueryThreads := 0
	for _, config := range results {
		if config.ChildBuildList == nil || len(config.ChildBuildList) == 0 {
			continue
		}
		for _, childTestRunnerID := range config.ChildBuildList {
			bbids += childTestRunnerID + ","
			counter++

			if counter == batchSize {
				sem <- struct{}{}
				totalNumberOFQueryThreads = totalNumberOFQueryThreads + 1
				// log.Printf("processing batch size of %d child builders info...", counter)
				bbids = bbids[:len(bbids)-1] // remove trailing ','
				wg.Add(1)
				go processBatch(bbids, totalNumberOFQueryThreads)
				counter = 0
				bbids = ""
			}
		}
	}
	log.Printf("Total number of bigquery threads generated of batch size %d: %d\n", batchSize, totalNumberOFQueryThreads)

	// Process the remaining batch
	if counter > 0 {
		log.Printf("processing batch size of %d remaining child builders info...", counter)
		bbids = bbids[:len(bbids)-1] // remove trailing ','
		sem <- struct{}{}
		wg.Add(1)
		go processBatch(bbids, totalNumberOFQueryThreads+1)
	}

	wg.Wait() // Wait for all goroutines to finish

	return childRunnerDurationMap
}

func appendToChildTestRunnerDurationMap(it *bigquery.RowIterator, childTestRunnerDurationMap map[string]int64) {
	// result iterator has duration for each child test runner
	for {
		var row []bigquery.Value
		err := it.Next(&row)
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Printf("failed to iterate results: %v\n", err)
		}

		// Check for null values and perform type assertions
		id, ok1 := row[0].(int64)
		if !ok1 && row[0] != nil {
			log.Println("id data type assertion failed")
		}

		duration, ok2 := row[1].(int64)
		if !ok2 && row[1] != nil {
			log.Println("duration data type assertion failed")
		}
		childTestRunnerDurationMap[strconv.FormatInt(id, 10)] = duration
	}
}

func invetigateSuschConfigs(suschConfig *configparser.SuiteSchedulerConfigs) {
	configMap := make(map[string]int)
	for _, config := range suschConfig.FetchAllConfigs() {

		//  1: NEW_BUILD
		//  2: DAILY
		//  3: WEEKLY
		//  4: CRON NOT suppported
		//  5: FORTNIGHTLY
		//  6: NEW_BUILD_3D
		//  7: MULTI_DUT

		switch config.GetLaunchCriteria().GetLaunchProfile() {
		case 1:
			if _, ok := configMap["new_build"]; !ok {
				configMap["new_build"] = 0
			}
			configMap["new_build"] = configMap["new_build"] + 1
		case 2:
			if _, ok := configMap["daily"]; !ok {
				configMap["daily"] = 0
			}
			configMap["daily"] = configMap["daily"] + 1
		case 3:
			if _, ok := configMap["weekly"]; !ok {
				configMap["weekly"] = 0
			}
			configMap["weekly"] = configMap["weekly"] + 1
		case 5:
			if _, ok := configMap["fortnightly"]; !ok {
				configMap["fortnightly"] = 0
			}
			configMap["fortnightly"] = configMap["fortnightly"] + 1
		case 6:
			if _, ok := configMap["new_build_3d"]; !ok {
				configMap["new_build_3d"] = 0
			}
			configMap["new_build_3d"] = configMap["new_build_3d"] + 1
		case 7:
			if _, ok := configMap["multi_dut"]; !ok {
				configMap["multi_dut"] = 0
			}
			configMap["multi_dut"] = configMap["multi_dut"] + 1
		}
	}
	log.Println(configMap)
}

func aggregateResults() {

	// Open the text file
	file, err := os.Open("result.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	// Read the file line by line
	scanner := bufio.NewScanner(file)
	records := []Record{}
	pattern := regexp.MustCompile(`duration (\d+),day (\d+), hour (\d+),config (\w+)`)

	for scanner.Scan() {
		line := scanner.Text()
		matches := pattern.FindStringSubmatch(line)
		if matches != nil {
			duration, _ := strconv.Atoi(matches[1])
			day, _ := strconv.Atoi(matches[2])
			hour, _ := strconv.Atoi(matches[3])
			config := matches[4]
			records = append(records, Record{Duration: duration, Day: day, Hour: hour, Config: config})
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Aggregate the durations
	aggregates := make(map[string]map[string]int)
	for _, record := range records {
		key := fmt.Sprintf("day %d", record.Day)
		if _, ok := aggregates[record.Config]; !ok {
			aggregate := make(map[string]int)
			aggregate[key] = record.Duration
			aggregates[record.Config] = aggregate
		}
		configAggregate := aggregates[record.Config]
		configAggregate[key] = record.Duration
	}

	// Print the results
	for config, aggregate := range aggregates {
		avg := 0
		for _, sum := range aggregate {
			avg = avg + sum
		}
		fmt.Printf("%s: %d\n", config, avg/(len(aggregate)*60))
	}

	fmt.Println(len(aggregates))

}

func invetigateCTPQueryResults(results []*TestResult) {
	configMap := make(map[string]int)
	for _, testResult := range results {
		configMap[testResult.ConfigName] = configMap[testResult.ConfigName] + 1
	}
	log.Printf("Total number of unique configs found: %d\n", len(configMap))
}

func writeCSV(results []*TestResult) {

	// Write to CSV
	err := writeTestResultsToCSV(results, "test_results.csv")
	if err != nil {
		log.Fatal("Error writing CSV:", err)
	}

	log.Println("CSV file written successfully.")
}

func writeTestResultsToCSV(results []*TestResult, filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"ID", "UserAgent", "ConfigName", "BuildCost",
		"Duration", "TotalChildTestRunners", "ChildTestRunnerDuration", "Day", "Hour",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write rows
	for _, result := range results {
		record := []string{
			strconv.FormatInt(result.ID, 10),
			result.UserAgent,
			result.ConfigName,
			result.BuildCost,
			strconv.FormatInt(result.Duration, 10),
			strconv.FormatInt(result.NumberOfChildTestRunners, 10),
			strconv.FormatInt(result.ChildTestRunnerDuration, 10),
			strconv.FormatInt(result.Day, 10),
			strconv.FormatInt(result.Hour, 10),
		}

		// Write the record to the CSV file
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}
