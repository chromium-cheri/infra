package som

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"golang.org/x/net/context"

	"infra/monitoring/client"
	"infra/monitoring/messages"

	"github.com/aryann/difflib"
	"github.com/luci/gae/service/datastore"
	"github.com/luci/gae/service/urlfetch"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/common/tsmon/field"
	"github.com/luci/luci-go/common/tsmon/metric"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"

	"bytes"
	"compress/zlib"
	"encoding/json"
)

const (
	productionAnalyticsID = "UA-55762617-1"
)

var (
	logdiffSize = metric.NewInt("sheriff_o_matic/analyzer/logdiff_size", "logdiff size over time", nil, field.String("tree"))
)

// LogDiff is the entity that will be stored in datastore.
type LogDiff struct {
	// ID is for GAE purpose
	ID string `gae:"$id"`
	// Diffs is the log diff object that will be used to construct the logdiff page.
	Diffs []byte `gae:",noindex"`
	// Master is the master name of these logs.
	Master string
	// Builder is the builder name of these logs.
	Builder string
	// BuildNum1 is the build number of the first log to be diffed.
	BuildNum1 int64
	// BuildNum2 is the build number of the second log to be diffed.
	BuildNum2 int64
	// Complete is recording completeness
	Complete bool
}

type logerr struct {
	log []string
	err error
}

// LogDiffJSONHandler will return log diff JSON as an API.
func LogDiffJSONHandler(ctx *router.Context) {
	c, w, p := ctx.Context, ctx.Writer, ctx.Params
	master := p.ByName("master")
	builder := p.ByName("builder")
	lo1, err := strconv.Atoi(p.ByName("buildNum1"))
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error converting string to integer: %v", err))
		return
	}
	lo2, err := strconv.Atoi(p.ByName("buildNum2"))
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error converting string to integer: %v", err))
		return
	}
	buildNum1 := int64(lo1)
	buildNum2 := int64(lo2)
	var diffs []*LogDiff
	q := datastore.NewQuery("LogDiff")
	q = q.Limit(1)
	q = q.Eq("Master", master).Eq("Builder", builder).Eq("BuildNum1", buildNum1).Eq("BuildNum2", buildNum2)
	err = datastore.GetAll(c, q, &diffs)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error retrieving diffs from datastore: %v", err))
		return
	}
	if len(diffs) <= 0 {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("Can't find specified logdiff"))
		return
	}

	if !diffs[0].Complete {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("Diff file in progress"))
		return
	}
	data := diffs[0].Diffs
	buffer := bytes.NewBuffer(data)
	reader, err := zlib.NewReader(buffer)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error decompressing logdiff: %v", err))
		return
	}
	tmp := new(bytes.Buffer)
	tmp.ReadFrom(reader)
	reader.Close()

	w.Header().Set("Content-Type", "application/json")
	w.Write(tmp.Bytes())
}

// LogdiffWorker is performing diff and storing on tasks in logdiff queue.
func LogdiffWorker(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request
	master := r.FormValue("master")
	builder := r.FormValue("builder")
	lastPass := r.FormValue("lastPass")
	lastFail := r.FormValue("lastFail")
	masURL, err := url.Parse(master)
	logging.Debugf(c, "Running LogDiff on %s %s %s %s", master, builder, lastPass, lastFail)

	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error parsing url: %v", err))
		return
	}
	Master := &messages.MasterLocation{URL: *masURL}
	lo1, err := strconv.Atoi(lastFail)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error converting string to integer: %v", err))
		return
	}
	lo2, err := strconv.Atoi(lastPass)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error converting string to integer: %v", err))
		return
	}
	buildNum1 := int64(lo1)
	buildNum2 := int64(lo2)
	reader := client.GetReader(c)
	logging.Debugf(c, "client.GetReader: %v", reader)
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
	logchan := make(chan *logerr)
	go func() {
		ret, err := client.StdioForStep(c, Master, builder, "steps", buildNum1)
		logchan <- &logerr{
			log: ret,
			err: err,
		}
	}()
	res2, err := client.StdioForStep(c, Master, builder, "steps", buildNum2)
	totSize := func(r []string) int {
		s := 0
		for _, line := range r {
			s += len(line)
		}
		return s
	}
	size2 := totSize(res2)
	logging.Debugf(c, "res2 size: %d", size2)
	logdiffSize.Set(c, int64(size2), "chromium-build2")
	res1 := <-logchan

	size1 := totSize(res1.log)
	logging.Debugf(c, "res1 size: %d", size1)
	logdiffSize.Set(c, int64(size1), "chromium-build1")

	if res1.err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error fetching log: %v", res1.err))
		return
	}
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error fetching log: %v", err))
		return
	}
	diffs := difflib.Diff(res1.log, res2)

	logging.Debugf(c, "diff count: %d", len(diffs))
	data, err := json.Marshal(diffs)
	logdiffSize.Set(c, int64(len(data)), "chromium-json")
	logging.Debugf(c, "logdiff json size: %d", len(data))

	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error marshaling JSON for logdiff: %v", err))
		return
	}

	var buffer bytes.Buffer
	writer := zlib.NewWriter(&buffer)
	writer.Write(data)
	writer.Close()

	diff := &LogDiff{ID: r.FormValue("ID")}
	logging.Debugf(c, "checking datastore for ID %v", []byte(diff.ID))

	err = datastore.RunInTransaction(c, func(ctx context.Context) error {
		if err := datastore.Get(ctx, diff); err != nil {
			return err
		}
		diff.Diffs = buffer.Bytes()
		logging.Debugf(ctx, "compressed diff json size: %d", len(diff.Diffs))
		logdiffSize.Set(c, int64(len(diff.Diffs)), "chromium-json-compressed")
		diff.Complete = true
		err = datastore.Put(ctx, diff)
		if err != nil {
			return err
		}
		return nil
	}, nil)

	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, fmt.Sprintf("error storing Logdiff txn: %v", err))
	}
}
