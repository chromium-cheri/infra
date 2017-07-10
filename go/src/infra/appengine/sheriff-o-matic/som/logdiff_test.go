package som

import (
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/net/context"

	"infra/monitoring/client"
	testhelper "infra/monitoring/client/test"
	"infra/monitoring/messages"

	"github.com/luci/gae/impl/dummy"
	"github.com/luci/gae/service/info"
	//"github.com/luci/luci-go/appengine/gaetesting"
	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/common/clock"
	"github.com/luci/luci-go/common/logging/gologger"
	"github.com/luci/luci-go/server/router"

	. "github.com/smartystreets/goconvey/convey"
	"net/url"
	"time"
)

func TestLogDiffJSONHandler(t *testing.T) {
	Convey("ok request", t, func() {
		c := newTestContext()
		c = info.SetFactory(c, func(ic context.Context) info.RawInterface {
			return giMock{dummy.Info(), "", clock.Now(c), nil}
		})
		c = client.WithReader(c, testhelper.MockReader{
			StdioForStepValue: []string{" ", " "},
			BuildExtracts: map[string]*messages.BuildExtract{
				"chromium": {},
			},
		})
		c = gologger.StdConfig.Use(c)

		q := datastore.NewQuery("LogDiff")
		results := []*LogDiff{}
		So(datastore.GetAll(c, q, &results), ShouldBeNil)
		So(results, ShouldBeEmpty)
		// trick to create a valid zlib header
		header, _ := hex.DecodeString("789C")
		logdiff := &LogDiff{
			Diffs:     header,
			Master:    "chromium.test",
			Builder:   "test",
			BuildNum1: 15038,
			BuildNum2: 15037,
			Complete:  true,
		}
		So(datastore.Put(c, logdiff), ShouldBeNil)
		w := httptest.NewRecorder()
		ctx := &router.Context{
			Context: c,
			Writer:  w,
			Request: makeGetRequest(),
			Params:  makeParams("master", "chromium.test", "builder", "test", "buildNum1", "15038", "buildNum2", "15037"),
		}
		LogDiffJSONHandler(ctx)
		So(w.Code, ShouldEqual, http.StatusOK)
	})

	Convey("bad request with bad query", t, func() {
		c := newTestContext()
		c = info.SetFactory(c, func(ic context.Context) info.RawInterface {
			return giMock{dummy.Info(), "", clock.Now(c), nil}
		})
		c = client.WithReader(c, testhelper.MockReader{
			StdioForStepValue: []string{" ", " "},
			BuildExtracts: map[string]*messages.BuildExtract{
				"chromium": {},
			},
		})
		c = gologger.StdConfig.Use(c)

		q := datastore.NewQuery("LogDiff")
		results := []*LogDiff{}
		So(datastore.GetAll(c, q, &results), ShouldBeNil)
		So(results, ShouldBeEmpty)
		//trick to create a valid zlib header
		header, _ := hex.DecodeString("789C")
		logdiff := &LogDiff{
			Diffs:     header,
			Master:    "chromium.test",
			Builder:   "test",
			BuildNum1: 15038,
			BuildNum2: 15037,
			Complete:  true,
		}
		So(datastore.Put(c, logdiff), ShouldBeNil)
		w := httptest.NewRecorder()
		ctx := &router.Context{
			Context: c,
			Writer:  w,
			Request: makeGetRequest(),
			Params:  makeParams("master", "chromium.test", "builder", "test", "buildNum1", "15038", "buildNum2", "15036"),
		}
		LogDiffJSONHandler(ctx)
		So(w.Code, ShouldEqual, http.StatusInternalServerError)
	})

	Convey("bad request with bad diff data", t, func() {
		c := newTestContext()
		c = info.SetFactory(c, func(ic context.Context) info.RawInterface {
			return giMock{dummy.Info(), "", clock.Now(c), nil}
		})
		c = client.WithReader(c, testhelper.MockReader{
			StdioForStepValue: []string{" ", " "},
			BuildExtracts: map[string]*messages.BuildExtract{
				"chromium": {},
			},
		})
		c = gologger.StdConfig.Use(c)

		q := datastore.NewQuery("LogDiff")
		results := []*LogDiff{}
		So(datastore.GetAll(c, q, &results), ShouldBeNil)
		So(results, ShouldBeEmpty)
		header := []byte("bad test")
		logdiff := &LogDiff{
			Diffs:     header,
			Master:    "chromium.test",
			Builder:   "test",
			BuildNum1: 15038,
			BuildNum2: 15037,
			Complete:  true,
			ID:        "test",
		}
		So(datastore.Put(c, logdiff), ShouldBeNil)
		w := httptest.NewRecorder()
		ctx := &router.Context{
			Context: c,
			Writer:  w,
			Request: makeGetRequest(),
			Params:  makeParams("master", "chromium.test", "builder", "test", "buildNum1", "15038", "buildNum2", "15037"),
		}
		LogDiffJSONHandler(ctx)
		So(w.Code, ShouldEqual, http.StatusInternalServerError)
	})
}

func TestLogdiffWorker(t *testing.T) {
	Convey("ok request", t, func() {
		c := newTestContext()
		c = info.SetFactory(c, func(ic context.Context) info.RawInterface {
			return giMock{dummy.Info(), "", time.Now(), nil}
		})
		c = setUpGitiles(c)

		c = client.WithReader(c, testhelper.MockReader{
			StdioForStepValue: []string{" ", " "},
			BuildExtracts: map[string]*messages.BuildExtract{
				"chromium": {},
			},
		})
		c = gologger.StdConfig.Use(c)

		q := datastore.NewQuery("LogDiff")
		results := []*LogDiff{}
		So(datastore.GetAll(c, q, &results), ShouldBeNil)
		So(results, ShouldBeEmpty)
		logdiff := &LogDiff{
			Master:    "chromium.test",
			Builder:   "test",
			BuildNum1: 15038,
			BuildNum2: 15037,
			Complete:  false,
			ID:        "test",
		}
		So(datastore.Put(c, logdiff), ShouldBeNil)

		w := httptest.NewRecorder()
		values := url.Values{}
		values.Set("lastFail", "15038")
		values.Set("lastPass", "15037")
		values.Set("master", "chromium.test")
		values.Set("builder", "test")
		values.Set("ID", "test")
		r := makePostRequest(values.Encode())
		r.PostForm = values

		ctx := &router.Context{
			Context: c,
			Writer:  w,
			Request: r,
			Params:  nil,
		}
		LogdiffWorker(ctx)

		So(w.Code, ShouldEqual, http.StatusOK)
	})

	Convey("bad request with bad url values", t, func() {
		c := newTestContext()
		c = info.SetFactory(c, func(ic context.Context) info.RawInterface {
			return giMock{dummy.Info(), "", time.Now(), nil}
		})
		c = setUpGitiles(c)

		c = client.WithReader(c, testhelper.MockReader{
			StdioForStepValue: []string{" ", " "},
			BuildExtracts: map[string]*messages.BuildExtract{
				"chromium": {},
			},
		})
		c = gologger.StdConfig.Use(c)

		q := datastore.NewQuery("LogDiff")
		results := []*LogDiff{}
		So(datastore.GetAll(c, q, &results), ShouldBeNil)
		So(results, ShouldBeEmpty)
		logdiff := &LogDiff{
			Master:    "chromium.test",
			Builder:   "test",
			BuildNum1: 15038,
			BuildNum2: 15037,
			Complete:  false,
			ID:        "test",
		}
		So(datastore.Put(c, logdiff), ShouldBeNil)

		w := httptest.NewRecorder()
		values := url.Values{}
		values.Set("lastFail", "")
		values.Set("lastPass", "15037")
		values.Set("master", "chromium.test")
		values.Set("builder", "test")
		values.Set("ID", "test")
		r := makePostRequest(values.Encode())
		r.PostForm = values

		ctx := &router.Context{
			Context: c,
			Writer:  w,
			Request: r,
			Params:  nil,
		}
		LogdiffWorker(ctx)

		So(w.Code, ShouldEqual, http.StatusInternalServerError)
	})

	Convey("bad request with no reader", t, func() {
		c := newTestContext()
		c = info.SetFactory(c, func(ic context.Context) info.RawInterface {
			return giMock{dummy.Info(), "", time.Now(), nil}
		})
		c = setUpGitiles(c)

		c = gologger.StdConfig.Use(c)

		q := datastore.NewQuery("LogDiff")
		results := []*LogDiff{}
		So(datastore.GetAll(c, q, &results), ShouldBeNil)
		So(results, ShouldBeEmpty)
		logdiff := &LogDiff{
			Master:    "chromium.test",
			Builder:   "test",
			BuildNum1: 15038,
			BuildNum2: 15037,
			Complete:  false,
			ID:        "test",
		}
		So(datastore.Put(c, logdiff), ShouldBeNil)

		w := httptest.NewRecorder()
		values := url.Values{}
		values.Set("lastFail", "15038")
		values.Set("lastPass", "15037")
		values.Set("master", "chromium.test")
		values.Set("builder", "test")
		values.Set("ID", "test")
		r := makePostRequest(values.Encode())
		r.PostForm = values

		ctx := &router.Context{
			Context: c,
			Writer:  w,
			Request: r,
			Params:  nil,
		}
		LogdiffWorker(ctx)

		So(w.Code, ShouldEqual, http.StatusInternalServerError)
	})
}
