// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package coverage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	structpb "github.com/golang/protobuf/ptypes/struct"
	"go.chromium.org/luci/common/logging"

	"infra/appengine/chrome-test-health/api"
	"infra/appengine/chrome-test-health/datastorage"
	"infra/appengine/chrome-test-health/internal/coverage/entities"

	"cloud.google.com/go/datastore"
)

var (
	ErrInternalServerError = errors.New("Internal Server Error")
)

const (
	chromiumProject    = "chromium/src"
	chromiumServerHost = "chromium.googlesource.com"
	chromiumRef        = "refs/heads/main"
)

type Client struct {
	// Refers to findit's cloud project
	FinditCloudProject string
	// Refers to chrome-test-health's cloud project
	ChromeTestHealthCloudProject string
	// References to findit-for-me's datastore
	coverageV1DsClient datastorage.IDataClient
	// References to chrome-test-health's datastore
	coverageV2DsClient datastorage.IDataClient
}

func (c *Client) Init(ctx context.Context) error {
	covV1DsClient, err := datastorage.NewDataStoreClient(ctx, c.FinditCloudProject)
	if err != nil {
		logging.Errorf(ctx, "Error connecting to %s", c.FinditCloudProject)
		return ErrInternalServerError
	}
	c.coverageV1DsClient = covV1DsClient

	covV2DsClient, err := datastorage.NewDataStoreClient(ctx, c.ChromeTestHealthCloudProject)
	if err != nil {
		logging.Errorf(ctx, "Error connecting to %s", c.ChromeTestHealthCloudProject)
		return ErrInternalServerError
	}
	c.coverageV2DsClient = covV2DsClient

	return nil
}

type CoveragePerDate struct {
	date    string
	covered float64
	total   float64
}

// getProjectConfig extracts out the code coverage default settings from the
// fetched FinditConfig entity for the given project.
func (c *Client) getProjectConfig(
	ctx context.Context,
	finditConfig *entities.FinditConfig,
	project string,
	config *api.GetProjectDefaultConfigResponse,
) error {
	code_cov_settings := map[string]interface{}{}
	err := json.Unmarshal(finditConfig.CodeCoverageSettings, &code_cov_settings)
	if err != nil {
		logging.Errorf(ctx, "Failed to unmarshall CodeCoverageSettings: %s", err)
		return ErrInternalServerError
	}

	defaultPostSubmitConfig := code_cov_settings["default_postsubmit_report_config"]
	if defaultPostSubmitConfig == nil {
		logging.Errorf(ctx, "Missing default_postsubmit_report_config from FinditConfig")
		return ErrInternalServerError
	}

	projectConfig := defaultPostSubmitConfig.(map[string]interface{})[project]
	if projectConfig == nil {
		logging.Errorf(ctx, "Missing config for project %s", project)
		return ErrInternalServerError
	}
	projectConfig = projectConfig.(map[string]interface{})

	config.GitilesHost = projectConfig.(map[string]interface{})["host"].(string)
	config.GitilesProject = projectConfig.(map[string]interface{})["project"].(string)
	config.GitilesRef = projectConfig.(map[string]interface{})["ref"].(string)

	return nil
}

func (c *Client) getBuilderOptions(
	ctx context.Context,
	luciProject string,
	host string,
	project string,
	finditConfig *entities.FinditConfig,
	config *api.GetProjectDefaultConfigResponse,
) error {
	code_cov_settings := map[string]interface{}{}
	err := json.Unmarshal(finditConfig.CodeCoverageSettings, &code_cov_settings)
	if err != nil {
		logging.Errorf(ctx, "Failed to unmarshall CodeCoverageSettings: %s", err)
		return ErrInternalServerError
	}

	postsubmitPlatformInfoMap := code_cov_settings["postsubmit_platform_info_map"]
	if postsubmitPlatformInfoMap == nil {
		logging.Errorf(ctx, "Missing postsubmit_platform_info_map from FinditConfig")
		return ErrInternalServerError
	}

	platformListForProject := postsubmitPlatformInfoMap.(map[string]interface{})[luciProject]

	var builderConfigDetails []*api.BuilderConfig
	for platform, builderConfigDetail := range platformListForProject.(map[string]interface{}) {
		bucket := builderConfigDetail.(map[string]interface{})["bucket"].(string)
		builder := builderConfigDetail.(map[string]interface{})["builder"].(string)
		postsubmitReport := entities.PostsubmitReport{}
		err := postsubmitReport.Filter(ctx, c.coverageV1DsClient, project, host, bucket, builder)
		if err != nil {
			continue
		}

		builderConfigDetails = append(builderConfigDetails, &api.BuilderConfig{
			Platform:       platform,
			Bucket:         bucket,
			Builder:        builder,
			UiName:         builderConfigDetail.(map[string]interface{})["ui_name"].(string),
			LatestRevision: postsubmitReport.GitilesCommitRevision,
		})
	}

	config.BuilderConfig = builderConfigDetails
	return nil
}

func (c *Client) getModifedBuilder(builder string, unitTestsOnly *bool) string {
	if unitTestsOnly == nil || !(*unitTestsOnly) {
		return builder
	}
	return fmt.Sprintf("%s_unit", builder)
}

// GetProjectDefaultConfig fetches the latest version of FinditConfig from the
// datastore and returns the desired configuration extracted from the entity.
func (c *Client) GetProjectDefaultConfig(
	ctx context.Context,
	req *api.GetProjectDefaultConfigRequest,
) (*api.GetProjectDefaultConfigResponse, error) {
	project := req.LuciProject
	finditConfig := &entities.FinditConfig{}
	if err := finditConfig.Get(ctx, c.coverageV1DsClient); err != nil {
		logging.Errorf(ctx, "%s", err.Error())
		return nil, ErrInternalServerError
	}

	response := &api.GetProjectDefaultConfigResponse{}
	if err := c.getProjectConfig(ctx, finditConfig, project, response); err != nil {
		return nil, err
	}

	if err := c.getBuilderOptions(ctx, project, response.GitilesHost,
		response.GitilesProject, finditConfig, response); err != nil {
		return nil, err
	}

	return response, nil
}

// GetCoverageSummary fetches the code coverage metrics/percentages for the specified
// configuration including the path or component list.
// The path param here can be a dir/file path like //foo/foo1/foo2/.
// Components param should be be a list of monorail components like ["C1>C2", "C3"]
// This endpoint accepts either path or component not both.
func (c *Client) GetCoverageSummary(ctx context.Context, req *api.GetCoverageSummaryRequest) (*api.GetCoverageSummaryResponse, error) {
	host := req.GitilesHost
	project := req.GitilesProject
	ref := req.GitilesRef
	revision := req.GitilesRevision
	path := req.Path
	components := req.Components
	unitTestsOnly := req.UnitTestsOnly
	bucket := req.Bucket
	builder := c.getModifedBuilder(req.Builder, &unitTestsOnly)

	err := c.UpdatePresubmitData(ctx)
	if err != nil {
		logging.Errorf(ctx, "%s", err)
	}

	var dataType string
	var nodes []string
	if path != "" {
		dataType = "dirs"
		nodes = append(nodes, path)
	} else {
		dataType = "components"
		nodes = components
	}

	var combinedSummary []*structpb.Struct = [](*structpb.Struct){}
	for _, node := range nodes {
		// Fetch the SummaryCoverageReport entity for the given configuration.
		summary := entities.SummaryCoverageData{}
		err := summary.Get(ctx, c.coverageV1DsClient, host, project, ref, revision, dataType, node, bucket, builder)
		if err != nil {
			logging.Errorf(ctx, "Error fetching SummaryCoverageData: %s", err)
			return nil, ErrInternalServerError
		}

		// Take the Data field out of the summary. The data field is compressed using
		// zlib, the following code decompresses that data and puts it into a struct.
		coverageDetailsStruct := structpb.Struct{}
		err = getStructFromCompressedData(summary.Data, &coverageDetailsStruct)
		if err != nil {
			logging.Errorf(ctx, "Unable to decompress the data: %s", err)
			return nil, ErrInternalServerError
		}

		combinedSummary = append(combinedSummary, &coverageDetailsStruct)
	}

	return &api.GetCoverageSummaryResponse{
		Summary: combinedSummary,
	}, nil
}

// getCoverageReportsForLastYear fetches the absolute code coverage reports
// for the last 365 days. These reports are specific to builder configuration
// which is supplied to this function as builder and bucket.
func (c *Client) getCoverageReportsForLastYear(
	ctx context.Context,
	bucket string,
	builder string,
) ([]entities.PostsubmitReport, error) {
	records := []entities.PostsubmitReport{}
	queryFilters := []datastorage.QueryFilter{
		{Field: "gitiles_commit.project", Operator: "=", Value: chromiumProject},
		{Field: "gitiles_commit.server_host", Operator: "=", Value: chromiumServerHost},
		{Field: "bucket", Operator: "=", Value: bucket},
		{Field: "builder", Operator: "=", Value: builder},
		{Field: "visible", Operator: "=", Value: true},
		{Field: "modifier_id", Operator: "=", Value: 0},
		{Field: "commit_timestamp", Operator: ">", Value: time.Now().Add(-time.Hour * 24 * 1)},
	}

	if err := c.coverageV1DsClient.Query(
		ctx, &records, "PostsubmitReport",
		queryFilters, "-commit_timestamp", 0,
	); err != nil {
		logging.Errorf(ctx, "PostsubmitReport: %w", err)
		return nil, ErrInternalServerError
	}

	return records, nil
}

// getCoverageNumbersForPath fetches absolute code coverage numbers for a given
// path for a given set of builder config & commit hashes. It returns
// per date numbers.
func (c *Client) getCoverageNumbersForPath(
	ctx context.Context,
	reports []entities.PostsubmitReport,
	path string,
	bucket string,
	builder string,
) []CoveragePerDate {
	return c.getCoverageNumbersHelper(ctx, reports, path, bucket, builder, "dirs")
}

// getCoverageNumbersForComponent fetches absolute code coverage numbers for a given
// component for a given set of builder config & commit hashes. It returns
// per date numbers.
func (c *Client) getCoverageNumbersForComponent(
	ctx context.Context,
	reports []entities.PostsubmitReport,
	path string,
	bucket string,
	builder string,
) []CoveragePerDate {
	return c.getCoverageNumbersHelper(ctx, reports, path, bucket, builder, "components")
}

func (c *Client) aggregateCoverageReports(
	aggregatedResults map[string]map[string]int64,
	data []CoveragePerDate,
) map[string]map[string]int64 {
	for _, c := range data {
		if _, ok := aggregatedResults[c.date]; !ok {
			aggregatedResults[c.date] = map[string]int64{
				"covered": 0,
				"total":   0,
			}
		}

		aggregatedResults[c.date]["covered"] = aggregatedResults[c.date]["covered"] + int64(c.covered)
		aggregatedResults[c.date]["total"] = aggregatedResults[c.date]["total"] + int64(c.total)
	}

	return aggregatedResults
}

// GetAbsoluteCoverageDataOneYear returns absolute coverage numbers for the last
// 365 days.
func (c *Client) GetAbsoluteCoverageDataOneYear(
	ctx context.Context,
	req *api.GetAbsoluteCoverageDataOneYearRequest,
) (*api.GetAbsoluteCoverageDataOneYearResponse, error) {
	// TODO (see crbug/1509667): Introduce Pagination & response
	// size optimization for GetAbsoluteCoverageDataOneYear API
	unitTestsOnly := req.UnitTestsOnly
	bucket := req.Bucket
	builder := c.getModifedBuilder(req.Builder, &unitTestsOnly)
	paths := req.Paths
	components := req.Components

	reportsLastYear, err := c.getCoverageReportsForLastYear(ctx, bucket, builder)
	if err != nil {
		return nil, err
	}

	aggregatedResults := make(map[string]map[string]int64)
	for _, path := range paths {
		data := c.getCoverageNumbersForPath(ctx, reportsLastYear, path, bucket, builder)
		aggregatedResults = c.aggregateCoverageReports(aggregatedResults, data)
	}

	for _, component := range components {
		data := c.getCoverageNumbersForComponent(ctx, reportsLastYear, component, bucket, builder)
		aggregatedResults = c.aggregateCoverageReports(aggregatedResults, data)
	}

	finalReports := []*api.AbsoluteCoverage{}
	for date, numbers := range aggregatedResults {
		absCov := &api.AbsoluteCoverage{
			Date:         date,
			LinesCovered: numbers["covered"],
			TotalLines:   numbers["total"],
		}
		finalReports = append(finalReports, absCov)
	}

	return &api.GetAbsoluteCoverageDataOneYearResponse{
		Reports: finalReports,
	}, nil
}

func (c *Client) UpdatePresubmitData(
	ctx context.Context,
) error {
	presubmitData, err := c.getPresubmitReportsForLastYear(ctx)
	if err != nil {
		logging.Errorf(ctx, "Error fetching Presubmit Reports")
	}
	patchsetMap := c.getMaxPatchsetToChange(presubmitData)

	for _, data := range presubmitData {
		err := c.storeSinglePresubmitData(
			ctx,
			&data,
			patchsetMap,
		)
		if err != nil {
			logging.Errorf(ctx, "Error storing CQ Cov data for this Presubmit Report: %s", err)
		}
	}

	return nil
}

// ---------- HELPER FUNCTIONS --------------------
func (c *Client) getCoverageNumbersHelper(
	ctx context.Context,
	reports []entities.PostsubmitReport,
	data string,
	bucket string,
	builder string,
	dataType string,
) []CoveragePerDate {
	coverageNumbers := []CoveragePerDate{}
	for _, report := range reports {
		// TODO: The Get method in these entities should return the object and error.
		// Currently the user has to create an empty entity object and supply it to
		// the function. See crbug/1509133
		summary := entities.SummaryCoverageData{}
		err := summary.Get(
			ctx, c.coverageV1DsClient,
			chromiumServerHost,
			chromiumProject,
			chromiumRef,
			report.GitilesCommitRevision,
			dataType,
			data,
			bucket,
			builder,
		)
		if err != nil {
			continue
		}
		coverageDetailsStruct := structpb.Struct{}
		err = getStructFromCompressedData(summary.Data, &coverageDetailsStruct)
		if err != nil {
			continue
		}
		metrics := coverageDetailsStruct.AsMap()
		for _, metric := range metrics["summaries"].([]interface{}) {
			metricMap := metric.(map[string]interface{})
			if metricMap["name"] == "line" {
				covNumber := CoveragePerDate{
					date:    report.CommitTimestamp.Format("2006-01-02"),
					covered: metricMap["covered"].(float64),
					total:   metricMap["total"].(float64),
				}
				coverageNumbers = append(coverageNumbers, covNumber)
			}
		}
	}
	return coverageNumbers
}

// createCqSummaryData takes in the new set of paths for which
// incremental code coverage data need to be created on the datastore
// This function also takes in few other arguments like timestamp, CL change
// number and the patchset to pinpoint the exact change where the files/dirs where
// changed
func (c *Client) createCqSummaryData(
	ctx context.Context,
	timestamp time.Time,
	change int64,
	patchset int64,
	isUnitTest bool,
	// pathData is a map of the form {"//a/b/c.ext" => [3, 4, 1]}
	// the key is the file/dir path, the valueis a slice with 3 elements. Explained below:
	// Index 0: Number of files (which are children of the above path) changed in the CL
	// 					that's incrementally covered. Note that if the path is a file then number of
	// 					files changed could be either 0 or 1
	// Index 1: Total number of files (which are children of the above path)
	// 					changed in the CL. Note that if the path is a file then this value
	// 					could only take the value 1
	// Index 2: 0 of the path is a file path, 1 if the path is a dir path
	pathData map[string][]int64,
) error {
	newSummaryCovData := []*entities.CQSummaryCoverageData{}
	keys := []*datastore.Key{}

	for path, data := range pathData {
		dataType := "files"
		if data[2] == 1 {
			dataType = "dirs"
		}

		// By default add the given file path and it's coverage data to the final set
		// of CQ summary data to be created
		newSummaryCovData = append(newSummaryCovData, &entities.CQSummaryCoverageData{
			Timestamp:         timestamp,
			Change:            change,
			Patchset:          patchset,
			IsUnitTest:        isUnitTest,
			Path:              path,
			DataType:          dataType,
			FilesCovered:      data[0],
			TotalFilesChanged: data[1],
		})

		isUnitTestsLiteral := "all"
		if isUnitTest {
			isUnitTestsLiteral = "unit"
		}
		// This key will be unique since a path can only
		// be changed once per CL
		key := datastore.NameKey(
			"CQSummaryCoverageData",
			fmt.Sprintf("%d$%s$%s$%s", change, dataType, path, isUnitTestsLiteral),
			nil,
		)
		keys = append(keys, key)
	}

	// create a new datastore client
	project := "chrome-test-health-staging"
	dsClient, err := datastore.NewClient(ctx, project)
	if err != nil {
		logging.Errorf(ctx, "Error with %s's datastore connection", project)
		return err
	}

	// Put all the entities (in the final-set) on the datastore
	// If an entity with the key exists, it will update that entity
	keys, err = dsClient.PutMulti(ctx, keys, newSummaryCovData)
	if err != nil {
		fmt.Println("Here")
		logging.Errorf(ctx, "Error putting entities in %s's datastore: %s", project, err)
		return err
	}
	return nil
}

// getPresubmitReportsForLastYear gets the Presubmit Coverage Reports from the
// datastore for the last 365 days
func (c *Client) getPresubmitReportsForLastYear(
	ctx context.Context,
) ([]entities.PresubmitCoverageData, error) {
	records := []entities.PresubmitCoverageData{}
	queryFilters := []datastorage.QueryFilter{
		{Field: "cl_patchset.server_host", Operator: "=", Value: "chromium-review.googlesource.com"},
		{Field: "update_timestamp", Operator: ">", Value: time.Now().Add(-time.Hour * 24 * 365)},
	}

	if err := c.coverageV1DsClient.Query(
		ctx, &records, "PresubmitCoverageData",
		queryFilters, nil, 5,
	); err != nil {
		logging.Errorf(ctx, "PresubmitCoverageData: %w", err)
		return nil, ErrInternalServerError
	}

	return records, nil
}

// getMaxPatchsetToChange returns a map. The key is the CL number
// and value is the latest patchset number for which we have
// presubmit reports for
func (c *Client) getMaxPatchsetToChange(
	presubmitData []entities.PresubmitCoverageData,
) map[int64]int64 {
	highestPatchsetMap := make(map[int64]int64)
	for _, data := range presubmitData {
		change := data.Change
		patchset := data.Patchset
		if val, ok := highestPatchsetMap[change]; !ok {
			highestPatchsetMap[change] = patchset
		} else {
			if patchset > val {
				highestPatchsetMap[change] = patchset
			}
		}
	}
	return highestPatchsetMap
}

// For each Presubmit Report, process the file coverage data and store it
// in the datastore
func (c *Client) storeSinglePresubmitData(
	ctx context.Context,
	presubmit *entities.PresubmitCoverageData,
	maxPatchsetMap map[int64]int64,
) error {
	m := map[string][]int64{}
	change := presubmit.Change
	patchset := presubmit.Patchset
	// if the patchset is not the latest patchset don't store it
	if maxPatchsetMap[change] != patchset {
		return nil
	}

	// For this presubmit data IncrementalPercentages is an array that stores
	// which files changed along with their incremental cov stats
	percentages := presubmit.IncrementalPercentages

	// Go over each changed files
	for _, pathData := range percentages {
		path := pathData.Path
		covered := pathData.CoveredLines
		total := pathData.TotalLines
		percentage := (covered * 100) / total

		// A file is considered covered if the incremental coverage on it is
		// greater than 70%
		isCovered := (percentage >= 70)

		// For each path walk over the path in reverse and store the files
		// changed & covered in the CL
		filesCovered := 0
		if isCovered {
			filesCovered = 1
		}

		m[path] = []int64{int64(filesCovered), 1, 0}
		curr := path
		parent := fmt.Sprintf("/%s", filepath.Dir(curr))
		for parent != curr {
			if val, ok := m[parent]; ok {
				m[parent][0] = val[0] + m[path][0]
				m[parent][1] = val[1] + m[path][1]
				m[parent][2] = 1
			} else {
				m[parent] = []int64{m[path][0], m[path][1], 1}
			}
			curr = parent
			parent = fmt.Sprintf("/%s", filepath.Dir(curr))
		}
	}

	// Add / at the end of each dir path
	finalMap := map[string][]int64{}
	for k, v := range m {
		if v[2] == 0 || k == "//" {
			finalMap[k] = []int64{v[0], v[1], v[2]}
			continue
		}

		finalMap[fmt.Sprintf("%s/", k)] = []int64{v[0], v[1], v[2]}
	}

	// create the CQ summary data from the computed finalMap
	return c.createCqSummaryData(
		ctx,
		presubmit.UpdateTimestamp,
		presubmit.Change,
		presubmit.Patchset,
		false,
		finalMap,
	)
}
