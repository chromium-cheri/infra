package client

import (
	"testing"

	"infra/monitoring/messages"

	"golang.org/x/net/context"

	. "github.com/smartystreets/goconvey/convey"
)

func TestTestResults(t *testing.T) {
	Convey("test test results", t, func() {
		trc := &testResults{}
		ctx := context.WithValue(context.Background(), testResultsKey, trc)
		Convey("cache tests", func() {
			trc.knownResults = knownResults{}
			trc.knownResults["test.master"] = map[string][]string{
				"test": {"builderA"},
			}

			res, err := trc.TestResults(ctx, &messages.MasterLocation{URL: *urlParse("https://build.chromium.org/p/other.master", t)}, "builderB", "test", 0)
			So(err, ShouldBeNil)
			So(res, ShouldBeNil)

			res, err = trc.TestResults(ctx, &messages.MasterLocation{URL: *urlParse("https://build.chromium.org/p/test.master", t)}, "builderB", "test", 0)
			So(err, ShouldBeNil)
			So(res, ShouldBeNil)

			res, err = trc.TestResults(ctx, &messages.MasterLocation{URL: *urlParse("https://build.chromium.org/p/test.master", t)}, "builderB", "foo", 0)
			So(err, ShouldBeNil)
			So(res, ShouldBeNil)
		})

	})
}

func TestBuilderTestHistory(t *testing.T) {
	Convey("IndexForBuildNum", t, func() {
		Convey("empty", func() {
			bth := &BuilderTestHistory{}
			_, err := bth.IndexForBuildNum(123)

			So(err, ShouldNotBeNil)
		})

		Convey("not empty", func() {
			bth := &BuilderTestHistory{
				BuildNumbers: []int64{10, 9, 8, 7, 6, 5, 4, 3},
			}
			_, err := bth.IndexForBuildNum(11)
			So(err, ShouldNotBeNil)

			idx, err := bth.IndexForBuildNum(7)
			So(err, ShouldBeNil)
			So(idx, ShouldEqual, 3)
		})
	})
	Convey("ResultsForBuildRange", t, func() {
		Convey("empty", func() {
			bth := &BuilderTestHistory{}
			_, err := bth.ResultsForBuildRange("foo_test", 123, 234)
			So(err, ShouldNotBeNil)
		})

		Convey("not empty", func() {
			bth := &BuilderTestHistory{
				BuildNumbers:   []int64{10, 9, 8, 7, 6, 5, 4, 3},
				ChromeRevision: []string{"10", "9", "8", "7", "6", "5", "4", "3"},
				Tests: map[string]*TestResultHistory{
					"foo_test": &TestResultHistory{
						Results: [][]interface{}{
							{float64(1), "A"},
							{float64(2), "B"},
							{float64(3), "CCB"},
							{float64(2), "A"},
							{float64(2), "CAB"},
						},
						Times: [][]int{},
					},
				},
				FailureMap: map[string]string{
					"A": "FAIL",
					"B": "PASS",
					"C": "CRASH",
				},
			}

			Convey("test exists, builds out of range", func() {
				_, err := bth.ResultsForBuildRange("foo_test", 11, 1)
				So(err, ShouldNotBeNil)
			})

			Convey("test exists, builds in range", func() {
				start, err := bth.IndexForBuildNum(10)
				So(err, ShouldBeNil)
				So(start, ShouldEqual, 0)

				end, err := bth.IndexForBuildNum(5)
				So(err, ShouldBeNil)
				So(end, ShouldEqual, 5)

				res, err := bth.ResultsForBuildRange("foo_test", 10, 5)
				So(err, ShouldBeNil)
				So(len(res), ShouldEqual, 6)
				So(res[0], ShouldResemble, &BuildTestResults{
					ChromeRevision: "10",
					BuildNumber:    10,
					Results:        []string{"FAIL"},
				})
				So(res[2], ShouldResemble, &BuildTestResults{
					ChromeRevision: "8",
					BuildNumber:    8,
					Results:        []string{"PASS"},
				})
				So(res[5], ShouldResemble, &BuildTestResults{
					ChromeRevision: "5",
					BuildNumber:    5,
					Results:        []string{"CRASH", "CRASH", "PASS"},
				})
			})
		})
	})
}
