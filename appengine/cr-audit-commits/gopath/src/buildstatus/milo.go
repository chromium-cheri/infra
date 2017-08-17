package buildstatus

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"appengine"
	"appengine/urlfetch"
)

// Give a build url, transform it to a json request (prpc)
// What we actually need is master/builder/buildnumber

type MiloBuild struct {
	SourceStamp struct {
		Changes []struct {
			Rev string `json: "rev"`
		} `json: "changes"`
	} `json: "sourceStamp"`

}

// GetBuildInfo requests from luci-milo the details for the build identified by
// m: mastername, b: buildername, n: build number.
//
// Returns the information in the form of the MiloBuild struct.
func GetBuildInfo(ctx appengine.Context, m, b, n string) (*MiloBuild, error) {
	 client := urlfetch.Client(ctx)
	 endpoint := "https://luci-milo.appspot.com/prpc/milo.Buildbot/GetBuildbotBuildJSON"
	 reqBody := map[string] string{
		 "master": m,
		 "builder": b,
		 "buildNum": n,
	 }
	 reqBodyJson, err := json.Marshal(reqBody)
	 if err != nil {
		 return nil, err
	 }
	 req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(reqBodyJson))
	 if err != nil {
		 return nil, err
	 }
	 // TODO(robertocn): Add an auth token for eventual support of internal builds.
	 req.Header.Add("Content-Type", "application/json")
	 req.Header.Add("Accept", "application/json")

	 resp, err := client.Do(req)
	 if err != nil{
		 return nil, err
	 }
	 defer resp.Body.Close()
	 body, err := ioutil.ReadAll(resp.Body)
	 if err != nil{
		 return nil, err
	 }
	 // Discard prefix )]}'
	 body = body[5:]
	 // Load the remainder as json.
	 var build_data map[string] interface{}
	 err = json.Unmarshal(body, &build_data)
	 if err != nil{
		 return nil, err
	 }

	 // The actual build json is encoded as base64 under the 'data' key.
	 data := build_data["data"].(string)
	 build_string, err := base64.RawStdEncoding.DecodeString(data)
	 if err != nil {
		 return nil, err
	 }

	 build := new(MiloBuild)
	 if err = json.Unmarshal([]byte(build_string), build); err != nil {
		 return nil, err
	 }
	 return build, nil
}
