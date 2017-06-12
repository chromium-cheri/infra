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

	"bytes"
	"encoding/json"
)
type diffJSON struct {
	Log string
	Type difflib.DeltaType
}

//This function will write log diff view
func LogDiffHandler(ctx *router.Context) {
	c, w, _ := ctx.Context, ctx.Writer, ctx.Params
	masURL,_ := url.Parse("chromium.webkit")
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
	res1, err1 := client.StdioForStep(c, Master, "WebKit Mac10.11 (dbg)", "steps", 9099)
	res2, err2 := client.StdioForStep(c, Master, "WebKit Mac10.11 (dbg)", "steps", 9098)
	if err1 != nil {
		logging.Errorf(c, "error getting gatekeeper rules: %v", err1)
	}
	if err2 != nil {
		logging.Errorf(c, "error getting gatekeeper rules: %v", err2)
	}
	diffs := difflib.Diff(res1,res2)
	//fmt.Fprint(w, res2)
	//diffResult := [][]byte{}
	//for i:=0; i<len(diffs);i++ {
	//	tmp,_ := json.Marshal(diffs[i])
	//	diffResult = append(diffResult,tmp)
	//}
	data, _ := json.Marshal(diffs)
	w.Header().Set("Content-Type", "application/json")
	//for _,data := range diffResult {
	//	w.Write(data)
	//}
	w.Write(data)
	//w.Header().Set("Content-Type", "text/html")
	//w.Write([]byte (difflib.HTMLDiff(string1,string2)))
	//w.Write([]byte(toHTML(res1, res2)))
	//log1 := ""
	//for i:=0;i<len(res1);i++ {
	//	log1 += res1[i]+"\n"
	//}
	//log2 := ""
	//for i:=0;i<len(res2);i++ {
	//	log2 += res2[i]+"\n"
	//}
	//differ := dmp.New()
	//diffs := differ.DiffMain(log1, log2, true)
	//w.Write([]byte("<html>" + differ.DiffPrettyHtml(diffs) + "</html>"))
}



func toHTML(seq1, seq2 []string) string {
	buf := bytes.NewBufferString("")
	i, j := 0, 0
	for _, d := range difflib.Diff(seq1, seq2) {
		buf.WriteString("<tr><td class=\"line-num\">")
		if d.Delta == difflib.Common || d.Delta == difflib.LeftOnly {
			i++
			fmt.Fprintf(buf, "%d</td><td", i)
			if d.Delta == difflib.LeftOnly {
				fmt.Fprint(buf, " class=\"deleted\"")
			}
			fmt.Fprintf(buf, "><pre>-%s</pre>", d.Payload)
		} else {
			buf.WriteString("</td><td>")
		}
		buf.WriteString("</td><td")
		if d.Delta == difflib.Common || d.Delta == difflib.RightOnly {
			j++
			if d.Delta == difflib.RightOnly {
				fmt.Fprint(buf, " class=\"added\"")
			}
			fmt.Fprintf(buf, "><pre>+%s</pre></td><td class=\"line-num\">%d", d.Payload, j)
		} else {
			buf.WriteString("></td><td class=\"line-num\">")
		}
		buf.WriteString("</td></tr>\n")
	}
	return buf.String()
}

//This function is now showing two raw log files in split view
func GetLogDiffHandler(ctx *router.Context) {
	//c, w, _ := ctx.Context, ctx.Writer, ctx.Params
	//logDiffPage := template.Must(template.ParseFiles("../frontend/elements/som-log-diff/som-log-diff.html"))
	//masURL,_ := url.Parse("chromium.mac")
	//Master := &messages.MasterLocation{URL: *masURL}
	//reader:= client.GetReader(c)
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
	//res1, err1 := client.StdioForStep(c, Master, "ios-simulator", "steps", 18014)
	//res2, err2 := client.StdioForStep(c, Master, "ios-simulator", "steps", 18015)
	//if err1 != nil || err2 != nil {
	//	fmt.Fprintf(w, "!!!!!!!!!!!!!!!!")
	//}
	//log1 := ""
	//for i:=0;i<len(res1);i++ {
	//	log1 += res1[i]+"\n"
	//}
	//log2 := ""
	//for i:=0;i<len(res2);i++ {
	//	log2 += res2[i]+"\n"
	//}
	//data := map[string]interface{}{
	//	"log1": log1,
	//	"log2": log2,
	//}
	//err := logDiffPage.Execute(w, data)
	//if err != nil {
	//	logging.Errorf(c, "while rendering logDiff: %s", err)
	//}
	c, w := ctx.Context, ctx.Writer
	diffPage := template.Must(template.ParseFiles("../frontend/elements/som-log-diff/index.html"))
	//data := map[string]interface{}{
	//	"Name":		"Log Diff",
	//}
	err := diffPage.Execute(w,nil)
	if err != nil {
		logging.Errorf(c, "while rendering index: %s", err)
	}
}