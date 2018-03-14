package frontend

import (
	"encoding/json"
	"io"
	"runtime"
	"time"

	"infra/appengine/test-results/model"

	"cloud.google.com/go/datastore"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/router"
	"golang.org/x/net/context"
	"google.golang.org/appengine"
)

var (
	lastMs = &runtime.MemStats{}
)

func dumpMemStats(ctx context.Context, msg string) {
	runtime.GC()
	ms := &runtime.MemStats{}
	runtime.ReadMemStats(ms)
	//logging.Infof(ctx, "TotalAlloc: %d", ms.TotalAlloc)
	logging.Infof(ctx, "[%s] Sys: %d (delta: %d), HeapObjects: %d (delta: %d)", msg, ms.Sys, int(ms.Sys)-int(lastMs.Sys), ms.HeapObjects, int(ms.HeapObjects)-int(lastMs.HeapObjects))
	lastMs = ms
	//logging.Infof(ctx, "HeapAlloc: %d", ms.HeapAlloc)
	//logging.Infof(ctx, "HeapObjects: %d", ms.HeapObjects)
}

func debugHandler(ctx *router.Context) {
	c, r, w := ctx.Context, ctx.Request, ctx.Writer

	gaec := appengine.NewContext(r)

	client, err := datastore.NewClient(gaec, "test-results-hrd")
	if err != nil {
		logging.Errorf(c, "ds client: %v", err)
		return
	}

	logging.Infof(c, "client: %v", client)

	testfileKey := datastore.IDKey("TestFile", 6717423358836736, nil)
	d := &model.TestFile{} //map[string]interface{}{}

	tf := &struct {
		BuildNumber int              `datastore:"build_number"`
		Builder     string           `datastore:"builder"`
		Master      string           `datastore:"master"`
		Name        string           `datastore:"name"`
		TestType    string           `datastore:"test_type"`
		Date        time.Time        `datastore:"date"`
		DataKeys    []*datastore.Key `datastore:"data_keys"`
	}{}

	dumpMemStats(c, "pre-testfile get")
	if err := client.Get(gaec, testfileKey, tf); err != nil {
		logging.Errorf(c, "get: %v", err)
	}

	logging.Infof(c, "data: %v", d)
	logging.Infof(c, "tf: %v", tf)
	// Now go fetch all of the DataEntry entities and deserialize them.

	dumpMemStats(c, "post-testfile get")
	/*
		allBytes := []byte{}
		for _, key := range tf.DataKeys {
			de := &model.DataEntry{}
			if err := client.Get(gaec, key, de); err != nil {
				logging.Errorf(c, "getting data entry: %v", err)
			}
			allBytes = append(allBytes, de.Data...)

		}
	*/
	reader := &dataEntryReader{
		Context: c,
		client:  client,
		keys:    tf.DataKeys,
	}

	a := &model.AggregateResult{}

	if err := json.NewDecoder(reader).Decode(a); err != nil {
		logging.Errorf(c, "decoding: %v", err)
	}

	dumpMemStats(c, "post json-unmarshal")
	logging.Infof(c, "ar: %v", a)
	logging.Infof(c, "current: %d", len(reader.current))
	w.Write([]byte("ok"))
}

// dataEntryReader is an io.Reader that reads from sequential DataEntry.
type dataEntryReader struct {
	context.Context

	client  *datastore.Client
	keys    []*datastore.Key
	current []byte
}

func (r *dataEntryReader) Read(buf []byte) (int, error) {
	count := 0
	for len(buf) > 0 {
		// Do we have current data?
		if len(r.current) > 0 {
			// Yes, load its remaining data into "buf".
			amount := copy(buf, r.current)
			buf, r.current = buf[amount:], r.current[amount:]
			count += amount
			continue
		}

		// No. Load the next blob from datastore.
		if len(r.keys) == 0 {
			// No more keys, so no more data.
			return count, io.EOF
		}

		de := &model.DataEntry{}
		if err := r.client.Get(r, r.keys[0], de); err != nil {
			logging.Errorf(r, "getting data entry: %v", err)
			return count, err
		}

		// Entry loaded. Re-enter our read loop.
		r.keys = r.keys[1:]
		r.current = de.Data
	}

	return count, nil
}
