// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package model

import (
	"crypto/sha1"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.chromium.org/gae/service/datastore"
	"go.chromium.org/luci/appengine/gaetesting"
	"go.chromium.org/luci/common/clock"
	"go.chromium.org/luci/common/clock/testclock"

	. "github.com/smartystreets/goconvey/convey"
)

var _ = fmt.Printf

func TestAnnotation(t *testing.T) {
	t.Parallel()

	Convey("Annotation", t, func() {
		c := gaetesting.TestingContext()
		cl := testclock.New(testclock.TestTimeUTC)
		c = clock.Set(c, cl)

		ann := &Annotation{
			Key:              "foobar",
			KeyDigest:        fmt.Sprintf("%x", sha1.Sum([]byte("foobar"))),
			ModificationTime: cl.Now(),
		}
		cl.Add(time.Hour)

		Convey("allows weird keys", func() {
			ann.Key = "hihih\"///////%20     lol"
			ann.KeyDigest = fmt.Sprintf("%x", sha1.Sum([]byte(ann.Key)))
			So(datastore.Put(c, ann), ShouldBeNil)
		})

		Convey("allows long keys", func() {
			// App engine key size limit is 500 characters
			ann.Key = strings.Repeat("annnn", 200)
			ann.KeyDigest = fmt.Sprintf("%x", sha1.Sum([]byte(ann.Key)))
			So(datastore.Put(c, ann), ShouldBeNil)
		})

		// Convey("checkAndGetBug", func() {
		// 	Convey("number", func() {
		// 		_, err := checkAndGetBug(MonorailBug{InputURL: "123123"})
		// 		So(err, ShouldNotBeNil)
		// 	})
		// 	Convey("bugs.chromium.org", func() {
		// 		_, err := checkAndGetBug(MonorailBug{InputURL: "bugs.chromium.org/aasasnans"})
		// 		So(err, ShouldNotBeNil)
		// 	})
		// 	Convey("bugs.chromium.org with id", func() {
		// 		res, err := checkAndGetBug(MonorailBug{InputURL: "bugs.chromium.org/?id=123123"})
		// 		So(err, ShouldBeNil)
		// 		So(res, ShouldResemble, MonorailBug{BugID: "123123", ProjectID: "chromium"})
		// 	})
		// 	Convey("crbug.com", func() {
		// 		res, err := checkAndGetBug(MonorailBug{InputURL: "crbug.com/123123"})
		// 		So(err, ShouldBeNil)
		// 		So(res, ShouldResemble, MonorailBug{BugID: "123123", ProjectID: "chromium"})
		// 	})
		// 	Convey("non-integer ID", func() {
		// 		_, err := checkAndGetBug(MonorailBug{InputURL: "crbug.com/abc"})
		// 		So(err, ShouldNotBeNil)
		// 	})
		// 	Convey("http", func() {
		// 		res, err := checkAndGetBug(MonorailBug{InputURL: "http://crbug.com/123123"})
		// 		So(err, ShouldBeNil)
		// 		So(res, ShouldResemble, MonorailBug{BugID: "123123", ProjectID: "chromium"})
		// 	})
		// 	Convey("colon delimited", func() {
		// 		res, err := checkAndGetBug(MonorailBug{InputURL: "fuchsia:1234"})
		// 		So(err, ShouldBeNil)
		// 		So(res, ShouldResemble, MonorailBug{BugID: "1234", ProjectID: "fuchsia"})
		// 	})
		// 	Convey("colon delimited bad project", func() {
		// 		_, err := checkAndGetBug(MonorailBug{InputURL: "chrome:1234"})
		// 		So(err, ShouldNotBeNil)
		// 	})
		// 	Convey("fuchsia full link", func() {
		// 		res, err := checkAndGetBug(MonorailBug{InputURL: "https://bugs.fuchsia.dev/p/fuchsia/issues/detail?id=37668&redir=1"})
		// 		So(err, ShouldBeNil)
		// 		So(res, ShouldResemble, MonorailBug{BugID: "37668", ProjectID: "fuchsia"})
		// 	})
		// 	Convey("fuchsia short link", func() {
		// 		res, err := checkAndGetBug(MonorailBug{InputURL: "http://fxb/9938"})
		// 		So(err, ShouldBeNil)
		// 		So(res, ShouldResemble, MonorailBug{BugID: "9938", ProjectID: "fuchsia"})
		// 	})
		// 	Convey("has bug data", func() {
		// 		res, err := checkAndGetBug(MonorailBug{BugID: "9938", ProjectID: "fuchsia"})
		// 		So(err, ShouldBeNil)
		// 		So(res, ShouldResemble, MonorailBug{BugID: "9938", ProjectID: "fuchsia"})
		// 	})
		// })

		Convey("with mocked checkAndGetBug", func() {
			Convey("add", func() {
				Convey("time", func() {
					changeS := `{"snoozeTime":123123}`
					needRefresh, err := ann.Add(c, strings.NewReader(changeS))

					So(err, ShouldBeNil)
					So(needRefresh, ShouldBeFalse)
					So(ann.SnoozeTime, ShouldEqual, 123123)
					So(ann.Bugs, ShouldBeNil)
					So(ann.Comments, ShouldBeNil)
					So(ann.ModificationTime, ShouldResemble, cl.Now())
				})

				Convey("bugs", func() {
					changeString := `{"bugs":[{"id": "123123", "projectId": "chromium"}]}`
					Convey("basic", func() {
						needRefresh, err := ann.Add(c, strings.NewReader(changeString))

						So(err, ShouldBeNil)
						So(needRefresh, ShouldBeTrue)
						So(ann.SnoozeTime, ShouldEqual, 0)
						So(ann.Bugs, ShouldResemble, []MonorailBug{{BugID: "123123", ProjectID: "chromium"}})
						So(ann.ModificationTime, ShouldResemble, cl.Now())

						Convey("duplicate bugs", func() {
							cl.Add(time.Hour)
							needRefresh, err = ann.Add(c, strings.NewReader(changeString))
							So(err, ShouldBeNil)
							So(needRefresh, ShouldBeFalse)

							So(ann.SnoozeTime, ShouldEqual, 0)
							So(ann.Bugs, ShouldResemble, []MonorailBug{{BugID: "123123", ProjectID: "chromium"}})
							So(ann.Comments, ShouldBeNil)
							// We aren't changing the annotation, so the modification time shouldn't update.
							So(ann.ModificationTime, ShouldResemble, cl.Now().Add(-time.Hour))
						})
					})

					Convey("bug error", func() {
						needRefresh, err := ann.Add(c, strings.NewReader("hi"))

						So(err, ShouldNotBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 0)
						So(ann.Bugs, ShouldBeNil)
						So(ann.Comments, ShouldBeNil)
						So(ann.ModificationTime, ShouldResemble, cl.Now().Add(-time.Hour))
					})
				})

				Convey("comments", func() {
					changeString := `{"comments":["woah", "man", "comments"]}`
					Convey("basic", func() {
						needRefresh, err := ann.Add(c, strings.NewReader(changeString))
						t := cl.Now()

						So(err, ShouldBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 0)
						So(ann.Bugs, ShouldBeNil)

						So(ann.Comments, ShouldResemble, []Comment{{"woah", "", t}, {"man", "", t}, {"comments", "", t}})
						So(ann.ModificationTime, ShouldResemble, t)
					})

					Convey("comments error", func() {
						needRefresh, err := ann.Add(c, strings.NewReader("plz don't add me"))

						So(err, ShouldNotBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 0)
						So(ann.Bugs, ShouldBeNil)
						So(ann.Comments, ShouldBeNil)
						So(ann.ModificationTime, ShouldResemble, cl.Now().Add(-time.Hour))
					})
				})
			})

			Convey("remove", func() {
				t := cl.Now()
				fakeComments := []Comment{{"hello", "", t}, {"world", "", t}, {"hehe", "", t}}
				fakeBugs := []MonorailBug{{BugID: "123123", ProjectID: "chromium"}, {BugID: "bug2", ProjectID: "fuchsia"}}
				ann.SnoozeTime = 100
				ann.Bugs = fakeBugs
				ann.Comments = fakeComments

				Convey("time", func() {
					changeS := `{"snoozeTime":true}`
					needRefresh, err := ann.Remove(c, strings.NewReader(changeS))

					So(err, ShouldBeNil)
					So(needRefresh, ShouldBeFalse)
					So(ann.SnoozeTime, ShouldEqual, 0)
					So(ann.Bugs, ShouldResemble, fakeBugs)
					So(ann.Comments, ShouldResemble, fakeComments)
					So(ann.ModificationTime, ShouldResemble, cl.Now())
				})

				Convey("bugs", func() {
					changeString := `{"bugs":[{"id": "123123", "projectId": "chromium"}]}`
					Convey("basic", func() {
						needRefresh, err := ann.Remove(c, strings.NewReader(changeString))

						So(err, ShouldBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 100)
						So(ann.Comments, ShouldResemble, fakeComments)
						So(ann.Bugs, ShouldResemble, []MonorailBug{{BugID: "bug2", ProjectID: "fuchsia"}})
						So(ann.ModificationTime, ShouldResemble, cl.Now())
					})

					Convey("bug error", func() {
						needRefresh, err := ann.Remove(c, strings.NewReader("badbugzman"))

						So(err, ShouldNotBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 100)
						So(ann.Bugs, ShouldResemble, fakeBugs)
						So(ann.Comments, ShouldResemble, fakeComments)
						So(ann.ModificationTime, ShouldResemble, cl.Now().Add(-time.Hour))
					})
				})

				Convey("comments", func() {
					Convey("basic", func() {
						changeString := `{"comments":[1]}`
						needRefresh, err := ann.Remove(c, strings.NewReader(changeString))

						So(err, ShouldBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 100)
						So(ann.Bugs, ShouldResemble, fakeBugs)
						So(ann.Comments, ShouldResemble, []Comment{{"hello", "", t}, {"hehe", "", t}})
						So(ann.ModificationTime, ShouldResemble, cl.Now())
					})

					Convey("bad format", func() {
						needRefresh, err := ann.Remove(c, strings.NewReader("don't do this"))

						So(err, ShouldNotBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 100)
						So(ann.Bugs, ShouldResemble, fakeBugs)
						So(ann.Comments, ShouldResemble, fakeComments)
						So(ann.ModificationTime, ShouldResemble, cl.Now().Add(-time.Hour))
					})

					Convey("invalid index", func() {
						changeString := `{"comments":[3]}`
						needRefresh, err := ann.Remove(c, strings.NewReader(changeString))

						So(err, ShouldNotBeNil)
						So(needRefresh, ShouldBeFalse)
						So(ann.SnoozeTime, ShouldEqual, 100)
						So(ann.Bugs, ShouldResemble, fakeBugs)
						So(ann.Comments, ShouldResemble, fakeComments)
						So(ann.ModificationTime, ShouldResemble, cl.Now().Add(-time.Hour))
					})
				})

			})
		})
	})
}
