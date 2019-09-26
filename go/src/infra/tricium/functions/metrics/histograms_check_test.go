package main

import (
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"

	tricium "infra/tricium/api/v1"
)

func analyzeTestFile(t *testing.T, name string, patch string, tempDir string) []*tricium.Data_Comment {
	// Mock current time for testing
	filePath := "test/src/" + name
	patchPath := "test/" + patch
	now = func() time.Time { return time.Date(2019, time.September, 18, 0, 0, 0, 0, time.UTC) }
	filesChanged := &diffsPerFile{
		addedLines:   map[string][]int{},
		removedLines: map[string][]int{},
	}
	getMilestoneDate = mockMilestoneDate
	if patch != "" {
		var err error
		filesChanged, err = getDiffsPerFile(patchPath)
		if err != nil {
			log.Fatalf("Failed to get diffs per file: %v", err)
		}

		// Original files will be put into tempDir
		getOriginalFiles([]string{filePath}, tempDir, patchPath)
	}
	// Assumes all test files are less than 100 lines in length
	filesChanged.addedLines[filePath] = makeRange(1, 100)
	return analyzeFile(filePath, tempDir, filesChanged)
}

// Mock function to get milestone date from server
func mockMilestoneDate(milestone int) (time.Time, error) {
	var date time.Time
	var err error
	switch milestone {
	// Use 50 to simulate if server responds with error
	case 50:
		err = errors.New("Bad milestone request")
	case 77:
		date, _ = time.Parse(dateMilestoneFormat, "2019-07-25T00:00:00")
	case 79:
		date, _ = time.Parse(dateMilestoneFormat, "2019-10-17T00:00:00")
	case 87:
		date, _ = time.Parse(dateMilestoneFormat, "2020-10-22T00:00:00")
	case 101:
		date, _ = time.Parse(dateMilestoneFormat, "2022-08-11T00:00:00")
	default:
		log.Fatalf("Invalid milestone date in test. Please add your own case")
	}
	return date, err
}

func TestHistogramsCheck(t *testing.T) {
	// Set up the temporary directory where we'll put original files in
	// The temporary directory should be cleaned up before exiting.
	tempDir, err := ioutil.TempDir("test", "get-original-file")
	if err != nil {
		log.Fatalf("Failed to setup temporary directory: %v", err)
	}
	defer func() {
		if err = os.RemoveAll(tempDir); err != nil {
			log.Fatalf("Failed to clean up temporary directory %q: %v", tempDir, err)
		}
	}()
	log.Printf("Created temporary directory %q.", tempDir)

	// GOOD tests
	Convey("Analyze XML file with obsolete message and no errors", t, func() {
		results := analyzeTestFile(t, "good/good_date.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			defaultExpiryInfo("test/src/good/good_date.xml"),
		})
	})

	Convey("Analyze XML file with no obsolete message and no errors: both owners individuals", t, func() {
		results := analyzeTestFile(t, "good/good_individuals.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			defaultExpiryInfo("test/src/good/good_individuals.xml"),
		})
	})

	Convey("Analyze XML file with obsolete milestone message and no errors: milestone expiry", t, func() {
		results := analyzeTestFile(t, "good/good_milestone.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   fmt.Sprintf("[INFO]: Expiry date is in 30 days"),
				StartLine: 3,
				Path:      "test/src/good/good_milestone.xml",
			},
		})
	})

	Convey("Analyze XML file with no obsolete message and no errors: both owners individuals", t, func() {
		currPath := "good/good_obsolete_date.xml"
		totalPath := "test/src/" + currPath
		results := analyzeTestFile(t, currPath, "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			defaultExpiryInfoLine(totalPath, 3),
			defaultExpiryInfoLine(totalPath, 13),
			defaultExpiryInfoLine(totalPath, 23),
			defaultExpiryInfoLine(totalPath, 33),
			defaultExpiryInfoLine(totalPath, 43),
			defaultExpiryInfoLine(totalPath, 53),
		})
	})

	Convey("Analyze XML file with no obsolete message and no errors: both owners individuals", t, func() {
		results := analyzeTestFile(t, "good/good_obsolete_milestone.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   fmt.Sprintf("[INFO]: Expiry date is in 30 days"),
				StartLine: 3,
				Path:      "test/src/good/good_obsolete_milestone.xml",
			},
		})
	})

	// EXPIRY tests
	Convey("Analyze XML file with no expiry", t, func() {
		results := analyzeTestFile(t, "expiry/no_expiry.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   noExpiryError,
				StartLine: 3,
				Path:      "test/src/expiry/no_expiry.xml",
			},
		})
	})

	Convey("Analyze XML file with expiry of never", t, func() {
		results := analyzeTestFile(t, "expiry/never_expiry_with_comment.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   neverExpiryInfo,
				StartLine: 3,
				Path:      "test/src/expiry/never_expiry_with_comment.xml",
			},
		})
	})

	Convey("Analyze XML file with expiry of never and no comment", t, func() {
		results := analyzeTestFile(t, "expiry/never_expiry_no_comment.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   neverExpiryInfo,
				StartLine: 3,
				Path:      "test/src/expiry/never_expiry_no_comment.xml",
			},
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   neverExpiryError,
				StartLine: 3,
				Path:      "test/src/expiry/never_expiry_no_comment.xml",
			},
		})
	})

	Convey("Analyze XML file with expiry in over one year", t, func() {
		results := analyzeTestFile(t, "expiry/over_year_expiry.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   farExpiryWarning,
				StartLine: 3,
				Path:      "test/src/expiry/over_year_expiry.xml",
			},
		})
	})

	Convey("Analyze XML file with expiry in past", t, func() {
		results := analyzeTestFile(t, "expiry/past_expiry.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   pastExpiryWarning,
				StartLine: 3,
				Path:      "test/src/expiry/past_expiry.xml",
			},
		})
	})

	Convey("Analyze XML file with badly formatted expiry", t, func() {
		results := analyzeTestFile(t, "expiry/unformatted_expiry.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   badExpiryError,
				StartLine: 3,
				Path:      "test/src/expiry/unformatted_expiry.xml",
			},
		})
	})

	// EXPIRY MILESTONE tests
	Convey("Simulate failure in fetching milestone data from server", t, func() {
		results := analyzeTestFile(t, "expiry/milestone/milestone_fetch_failed.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   milestoneFailure,
				StartLine: 3,
				Path:      "test/src/expiry/milestone/milestone_fetch_failed.xml",
			},
		})
	})

	Convey("Analyze XML file with expiry in over one year: milestone", t, func() {
		results := analyzeTestFile(t, "expiry/milestone/over_year_milestone.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   farExpiryWarning,
				StartLine: 3,
				Path:      "test/src/expiry/milestone/over_year_milestone.xml",
			},
		})
	})

	Convey("Analyze XML file with expiry in over one year: 3-number milestone", t, func() {
		results := analyzeTestFile(t, "expiry/milestone/over_year_milestone_3.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   farExpiryWarning,
				StartLine: 3,
				Path:      "test/src/expiry/milestone/over_year_milestone_3.xml",
			},
		})
	})

	Convey("Analyze XML file with expiry in past: milestone", t, func() {
		results := analyzeTestFile(t, "expiry/milestone/past_milestone.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   pastExpiryWarning,
				StartLine: 3,
				Path:      "test/src/expiry/milestone/past_milestone.xml",
			},
		})
	})

	Convey("Analyze XML file with badly formatted expiry: similar to milestone", t, func() {
		results := analyzeTestFile(t, "expiry/milestone/unformatted_milestone.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
				Message:   badExpiryError,
				StartLine: 3,
				Path:      "test/src/expiry/milestone/unformatted_milestone.xml",
			},
		})
	})

	// OBSOLETE tests
	Convey("Analyze XML file with no date in obsolete message", t, func() {
		results := analyzeTestFile(t, "obsolete/obsolete_no_date.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Obsolete"),
				Message:   obsoleteDateError,
				StartLine: 4,
				Path:      "test/src/obsolete/obsolete_no_date.xml",
			},
			defaultExpiryInfo("test/src/obsolete/obsolete_no_date.xml"),
		})
	})

	Convey("Analyze XML file with badly formatted date in obsolete message", t, func() {
		currPath := "obsolete/obsolete_unformatted_date.xml"
		totalPath := "test/src/" + currPath
		results := analyzeTestFile(t, currPath, "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			makeObsoleteDateError(totalPath, 4),
			defaultExpiryInfoLine(totalPath, 3),
			makeObsoleteDateError(totalPath, 14),
			defaultExpiryInfoLine(totalPath, 13),
			makeObsoleteDateError(totalPath, 24),
			defaultExpiryInfoLine(totalPath, 23),
			makeObsoleteDateError(totalPath, 34),
			defaultExpiryInfoLine(totalPath, 33),
			makeObsoleteDateError(totalPath, 44),
			defaultExpiryInfoLine(totalPath, 43),
		})
	})

	// OWNER tests
	Convey("Analyze XML file with error: only one owner", t, func() {
		results := analyzeTestFile(t, "owners/one_owner.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Owners"),
				Message:   oneOwnerError,
				StartLine: 4,
				Path:      "test/src/owners/one_owner.xml",
			},
			defaultExpiryInfo("test/src/owners/one_owner.xml"),
		})
	})

	Convey("Analyze XML file with error: no owners", t, func() {
		results := analyzeTestFile(t, "owners/no_owners.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Owners"),
				Message:   oneOwnerError,
				StartLine: 3,
				Path:      "test/src/owners/no_owners.xml",
			},
			defaultExpiryInfo("test/src/owners/no_owners.xml"),
		})
	})

	Convey("Analyze XML file with error: first owner is team", t, func() {
		results := analyzeTestFile(t, "owners/first_team_owner.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Owners"),
				Message:   firstOwnerTeamError,
				StartLine: 4,
				Path:      "test/src/owners/first_team_owner.xml",
			},
			defaultExpiryInfo("test/src/owners/first_team_owner.xml"),
		})
	})

	Convey("Analyze XML file with multiple owner errors", t, func() {
		results := analyzeTestFile(t, "owners/first_team_one_owner.xml", "", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			{
				Category:  fmt.Sprintf("%s/%s", category, "Owners"),
				Message:   oneOwnerError,
				StartLine: 4,
				Path:      "test/src/owners/first_team_one_owner.xml",
			},
			{
				Category:  fmt.Sprintf("%s/%s", category, "Owners"),
				Message:   firstOwnerTeamError,
				StartLine: 4,
				Path:      "test/src/owners/first_team_one_owner.xml",
			},
			defaultExpiryInfo("test/src/owners/first_team_one_owner.xml"),
		})
	})

	// REMOVED HISTOGRAM tests
	Convey("Analyze XML file with error: histogram deleted", t, func() {
		results := analyzeTestFile(t, "rm/remove_histogram.xml", "diff.patch", tempDir)
		So(results, ShouldResemble, []*tricium.Data_Comment{
			defaultExpiryInfo("test/src/rm/remove_histogram.xml"),
			{
				Category: fmt.Sprintf("%s/%s", category, "Removed"),
				Message:  fmt.Sprintf(removedHistogramError, "Test.Histogram2"),
				Path:     "test/src/rm/remove_histogram.xml",
			},
		})
	})
}

func defaultExpiryInfo(path string) *tricium.Data_Comment {
	return defaultExpiryInfoLine(path, 3)
}

func defaultExpiryInfoLine(path string, startLine int) *tricium.Data_Comment {
	return &tricium.Data_Comment{
		Category:  fmt.Sprintf("%s/%s", category, "Expiry"),
		Message:   fmt.Sprintf("[INFO]: Expiry date is in 104 days"),
		StartLine: int32(startLine),
		Path:      path,
	}
}

func makeObsoleteDateError(path string, startLine int) *tricium.Data_Comment {
	return &tricium.Data_Comment{
		Category:  fmt.Sprintf("%s/%s", category, "Obsolete"),
		Message:   obsoleteDateError,
		StartLine: int32(startLine),
		Path:      path,
	}
}

func makeRange(min, max int) []int {
	a := make([]int, max-min+1)
	for i := range a {
		a[i] = min + i
	}
	return a
}
