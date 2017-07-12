package som

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/gae/service/info"
	"github.com/luci/luci-go/appengine/gaetesting"
	"github.com/luci/luci-go/server/router"

	"github.com/luci/luci-go/common/logging/gologger"
	. "github.com/smartystreets/goconvey/convey"
	"infra/appengine/sheriff-o-matic/som"
)

func newTestContext() context.Context {
	ctx := gaetesting.TestingContext()
	ta := datastore.GetTestable(ctx)
	ta.Consistent(true)
	ctx = gologger.StdConfig.Use(ctx)
	return ctx
}

type giMock struct {
	info.RawInterface
	token  string
	expiry time.Time
	err    error
}

func (gi giMock) AccessToken(scopes ...string) (token string, expiry time.Time, err error) {
	return gi.token, gi.expiry, gi.err
}

func TestGetLogDiffHandler(t *testing.T) {
	Convey("ok request", t, func() {
		c := newTestContext()

		c = gologger.StdConfig.Use(c)

		w := httptest.NewRecorder()
		ctx := &router.Context{
			Context: c,
			Writer:  w,
			Request: makeGetRequest(),
			Params:  makeParams("master", "chromium.test", "builder", "test", "buildNum1", "15038", "buildNum2", "15037"),
		}
		som.GetLogDiffHandler(ctx)
		So(w.Code, ShouldEqual, http.StatusOK)
	})
}
