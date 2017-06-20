package som

import (
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"

	"infra/monitoring/client"
	"infra/monitoring/messages"

	"github.com/aryann/difflib"
	"github.com/luci/gae/service/urlfetch"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"

	//"encoding/json"
	"github.com/luci/gae/service/datastore"

	"encoding/json"
)

type logDiff struct {
	diffs   []difflib.DiffRecord
	master  string
	builder string
	log1    int64
	log2    int64
}

// LogDiffHandler will write log diff JSON as an API
func LogDiffHandler(ctx *router.Context) {
	c, w, _ := ctx.Context, ctx.Writer, ctx.Params
	//rawURL := p.ByName("master")
	//builder := p.ByName("builder")
	//lo1, _ := strconv.Atoi(p.ByName("log1"))
	//lo2, _ := strconv.Atoi(p.ByName("log2"))
	//log1 := int64(lo1)
	//log2 := int64(lo2)
	//masURL, _ := url.Parse(rawURL)
	//Master := &messages.MasterLocation{URL: *masURL}
	//reader := client.GetReader(c)
	//if reader == nil {
	//	transport, err := auth.GetRPCTransport(c, auth.AsSelf)
	//	if err != nil {
	//		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error getting transport: %v", err))
	//		return
	//	}
	//	c = urlfetch.Set(c, transport)
	//
	//	miloReader, err := client.NewMiloReader(c, "")
	//	if err != nil {
	//		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error creating milo client: %v", err))
	//		return
	//	}
	//	memcachingReader := client.NewMemcacheReader(miloReader)
	//	c = client.WithReader(c, memcachingReader)
	//}
	//res1, err1 := client.StdioForStep(c, Master, builder, "steps", log1)
	//res2, err2 := client.StdioForStep(c, Master, builder, "steps", log2)
	//if err1 != nil {
	//	logging.Errorf(c, "error getting gatekeeper rules: %v", err1)
	//}
	//if err2 != nil {
	//	logging.Errorf(c, "error getting gatekeeper rules: %v", err2)
	//}
	//diffs := difflib.Diff(res1, res2)
	var diffs []*logDiff
	q := datastore.NewQuery("logdiff")
	q = q.Limit(1)
	datastore.Get(c, diffs)
	//diff := diffs[0]
	data, _ := json.Marshal(diffs)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(data))
}

// GetLogDiffHandler is showing inline logdiff in a separate page
func GetLogDiffHandler(ctx *router.Context) {
	c, w, p := ctx.Context, ctx.Writer, ctx.Params
	rawURL := p.ByName("master")
	builder := p.ByName("builder")
	lo1, _ := strconv.Atoi(p.ByName("log1"))
	lo2, _ := strconv.Atoi(p.ByName("log2"))
	log1 := int64(lo1)
	log2 := int64(lo2)
	diffPage := template.Must(template.ParseFiles("./log-index.html"))
	data := map[string]interface{}{
		"master":  rawURL,
		"builder": builder,
		"log1":    log1,
		"log2":    log2,
	}
	err := diffPage.Execute(w, data)
	if err != nil {
		logging.Errorf(c, "while rendering index: %s", err)
	}
}

// GetDiffJobHandler is handling task queue requests
func GetDiffJobHandler(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request
	logging.Errorf(c, "handler called\n")
	master := r.FormValue("master")
	builder := r.FormValue("builder")
	lastPass := r.FormValue("lastPass")
	lastFail := r.FormValue("lastFail")
	masURL, _ := url.Parse(master)
	Master := &messages.MasterLocation{URL: *masURL}
	lo1, _ := strconv.Atoi(lastPass)
	lo2, _ := strconv.Atoi(lastFail)
	log1 := int64(lo1)
	log2 := int64(lo2)
	reader := client.GetReader(c)
	if reader == nil {
		transport, err := auth.GetRPCTransport(c, auth.AsSelf)
		if err != nil {
			errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error getting transport: %v", err))
			return
		}
		c = urlfetch.Set(c, transport)

		miloReader, err := client.NewMiloReader(c, "")
		if err != nil {
			errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error creating milo client: %v", err))
			return
		}
		memcachingReader := client.NewMemcacheReader(miloReader)
		c = client.WithReader(c, memcachingReader)
	}
	res1, err1 := client.StdioForStep(c, Master, builder, "steps", log1)
	res2, err2 := client.StdioForStep(c, Master, builder, "steps", log2)
	if err1 != nil {
		logging.Errorf(c, "error getting gatekeeper rules: %v", err1)
	}
	if err2 != nil {
		logging.Errorf(c, "error getting gatekeeper rules: %v", err2)
	}

	key := datastore.NewKey(c, "logdiff", "stringID", 0, nil)
	diffs := difflib.Diff(res1, res2)
	if err := datastore.Put(c, key, &logDiff{diffs, master, builder, log1, log2}); err != nil {
		logging.Errorf(c, "error putting into datastore: %v", err)
	}
}
