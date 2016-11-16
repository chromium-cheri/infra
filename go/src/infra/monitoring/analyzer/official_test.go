package analyzer

import (
	"strconv"
	"testing"

	"infra/monitoring/messages"

	clientTest "infra/monitoring/client/test"

	. "github.com/smartystreets/goconvey/convey"
)

func TestGetVersionNumber(t *testing.T) {
	Convey("TestGetVersionNumber", t, func() {
		Convey("no configure", func() {
			b := &messages.Build{
				Steps: []messages.Step{
					{
						Name: "foobar",
					},
				},
			}

			_, err := getVersionNumber(b)
			So(err, ShouldNotBeNil)
		})

		Convey("has configure", func() {
			b := &messages.Build{
				Steps: []messages.Step{
					{
						Name: "Configure",
						Text: []string{
							"Version: 22.0.blah",
						},
					},
				},
			}

			version, err := getVersionNumber(b)
			So(err, ShouldBeNil)
			So(version, ShouldEqual, "22.0")
		})
	})
}

func TestOfficialImportantFailures(t *testing.T) {
	Convey("TestOfficialImportantFailures", t, func() {
		getVersionNumber = func(b *messages.Build) (string, error) {
			return strconv.Itoa(int(b.Number)) + ".0", nil
		}
		mr := &clientTest.MockReader{
			BuildValue: &messages.Build{
				Number: 2,
				Steps: []messages.Step{
					{
						Results: []interface{}{
							3,
						},
						IsFinished: true,
					},
				},
			},
		}
		a := newTestAnalyzer(mr, 0, 10)

		Convey("basic", func() {
			failures, err := a.officialImportantFailures(nil, "", []int64{1})
			So(err, ShouldBeNil)
			So(failures, ShouldResemble, []*messages.BuildStep{
				{
					Build: mr.BuildValue,
					Step:  &mr.BuildValue.Steps[0],
				},
			})

		})
	})
}
