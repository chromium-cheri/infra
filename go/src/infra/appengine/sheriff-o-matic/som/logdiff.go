package som

import (
	"fmt"
	"net/http"
	"net/url"
	"html/template"


	"infra/monitoring/client"
	"infra/monitoring/messages"

	"github.com/luci/gae/service/urlfetch"
	"github.com/luci/luci-go/common/logging"
	"github.com/luci/luci-go/server/auth"
	"github.com/luci/luci-go/server/router"
	"github.com/aryann/difflib"

	"encoding/json"
)
type diffJSON struct {
	Log string
	Type difflib.DeltaType
}

//This function acts as an API, returning each log line and its diff status
func LogDiffHandler(ctx *router.Context) {
	c, w, _ := ctx.Context, ctx.Writer, ctx.Params
	masURL, _ := url.Parse("chromium.mac")
	Master := &messages.MasterLocation{URL: *masURL}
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
	res1, err1 := client.StdioForStep(c, Master, "ios-simulator", "steps", 18014)
	res2, err2 := client.StdioForStep(c, Master, "ios-simulator", "steps", 18015)
	if err1 != nil {
		logging.Errorf(c, "error getting gatekeeper rules: %v", err1)
	}
	if err2 != nil {
		logging.Errorf(c, "error getting gatekeeper rules: %v", err2)
	}
	diffs := difflib.Diff(res1, res2)
	diffResult := [][]byte{}
	for i := 0; i < len(diffs); i++ {
		tmp, _ := json.Marshal(diffs[i])
		diffResult = append(diffResult, tmp)
	}
	w.Header().Set("Content-Type", "application/json")
	for _, data := range diffResult {
		w.Write(data)
	}
}

//This function is showing two raw log files in split view
func GetLogDiffHandler(ctx *router.Context) {
	c, w, _ := ctx.Context, ctx.Writer, ctx.Params
	logDiffPage := template.Must(template.ParseFiles("../frontend/elements/som-log-diff/som-log-diff.html"))
	masURL,_ := url.Parse("chromium.mac")
	Master := &messages.MasterLocation{URL: *masURL}
	reader:= client.GetReader(c)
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
	res1, err1 := client.StdioForStep(c, Master, "ios-simulator", "steps", 18014)
	res2, err2 := client.StdioForStep(c, Master, "ios-simulator", "steps", 18015)
	if err1 != nil || err2 != nil {
		fmt.Fprintf(w, "!!!!!!!!!!!!!!!!")
	}
	log1 := ""
	for i:=0;i<len(res1);i++ {
		log1 += res1[i]+"\n"
	}
	log2 := ""
	for i:=0;i<len(res2);i++ {
		log2 += res2[i]+"\n"
	}
	data := map[string]interface{}{
		"log1": log1,
		"log2": log2,
	}
	err := logDiffPage.Execute(w, data)
	if err != nil {
		logging.Errorf(c, "while rendering logDiff: %s", err)
	}
}