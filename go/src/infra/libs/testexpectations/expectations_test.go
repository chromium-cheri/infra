package testexpectations

import (
	"strings"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestUpdateExpectations(t *testing.T) {
	Convey("Update empty", t, func() {
		fs := &FileSet{
			Files: []*File{
				{
					Path:         "/some/path",
					Expectations: []*ExpectationStatement{},
				},
			},
		}

		err := fs.UpdateExpectation(&ExpectationStatement{})
		So(err, ShouldBeNil)
	})

	Convey("Update basic, single file", t, func() {
		fs := &FileSet{
			Files: []*File{
				{
					Path: "/some/path",
					Expectations: []*ExpectationStatement{
						{
							TestName:     "/third_party/test_name",
							Expectations: []string{"PASS"},
						},
					},
				},
			},
		}

		cl := fs.ToCL()
		So(cl, ShouldNotBeNil)
		So(len(cl), ShouldEqual, 1)

		So(cl["/some/path"], ShouldEqual, "/third_party/test_name [ PASS ]")

		err := fs.UpdateExpectation(&ExpectationStatement{
			TestName:     "/third_party/test_name",
			Expectations: []string{"PASS", "FAIL"},
		})
		So(err, ShouldBeNil)

		cl = fs.ToCL()
		So(cl, ShouldNotBeNil)
		So(len(cl), ShouldEqual, 1)

		So(cl["/some/path"], ShouldEqual, "/third_party/test_name [ PASS FAIL ]")
	})

	Convey("Update basic, multiple files and tests", t, func() {
		fs := &FileSet{
			Files: []*File{
				{
					Path: "/some/path1",
					Expectations: []*ExpectationStatement{
						{
							Original:     "/third_party/test_name1 [ PASS ]",
							TestName:     "/third_party/test_name1",
							Expectations: []string{"PASS"},
						},
						{
							Original:     "/third_party/test_name1b [ FAIL ]",
							TestName:     "/third_party/test_name1b",
							Expectations: []string{"FAIL"},
						},
					},
				},
				{
					Path: "/some/path2",
					Expectations: []*ExpectationStatement{
						{
							Original:     "/third_party/test_name2 [ PASS ]",
							TestName:     "/third_party/test_name2",
							Expectations: []string{"PASS"},
						},
					},
				},
			},
		}

		cl := fs.ToCL()
		So(cl, ShouldNotBeNil)
		So(len(cl), ShouldEqual, 0)

		err := fs.UpdateExpectation(&ExpectationStatement{
			TestName:     "/third_party/test_name1",
			Expectations: []string{"PASS", "FAIL"},
		})
		So(err, ShouldBeNil)

		cl = fs.ToCL()
		So(cl, ShouldNotBeNil)
		So(len(cl), ShouldEqual, 1)

		So(cl["/some/path1"], ShouldEqual, strings.Join([]string{
			"/third_party/test_name1 [ PASS FAIL ]",
			"/third_party/test_name1b [ FAIL ]",
		}, "\n"))

		So(cl["/some/path2"], ShouldEqual, "")
	})

	Convey("Update basic, comments, multiple files and tests", t, func() {
		fs := &FileSet{
			Files: []*File{
				{
					Path: "/some/path1",
					Expectations: []*ExpectationStatement{
						{
							Original: "# a comment",
							Comment:  "# a comment",
						},
						{
							Original: "",
							Comment:  "",
						},
						{
							Original:     "/third_party/test_name1 [ PASS ]",
							TestName:     "/third_party/test_name1",
							Expectations: []string{"PASS"},
						},
						{
							Original:     "/third_party/test_name1b [ FAIL ]",
							TestName:     "/third_party/test_name1b",
							Expectations: []string{"FAIL"},
						},
					},
				},
				{
					Path: "/some/path2",
					Expectations: []*ExpectationStatement{
						{
							Original:     "/third_party/test_name2 [ PASS ]",
							TestName:     "/third_party/test_name2",
							Expectations: []string{"PASS"},
						},
					},
				},
			},
		}

		cl := fs.ToCL()
		So(cl, ShouldNotBeNil)
		So(len(cl), ShouldEqual, 0)

		err := fs.UpdateExpectation(&ExpectationStatement{
			TestName:     "/third_party/test_name1",
			Expectations: []string{"PASS", "FAIL"},
		})
		So(err, ShouldBeNil)

		cl = fs.ToCL()
		So(cl, ShouldNotBeNil)
		So(len(cl), ShouldEqual, 1)

		So(cl["/some/path1"], ShouldEqual, strings.Join([]string{
			"# a comment",
			"",
			"/third_party/test_name1 [ PASS FAIL ]",
			"/third_party/test_name1b [ FAIL ]",
		}, "\n"))

		So(cl["/some/path2"], ShouldEqual, "")
	})
}
