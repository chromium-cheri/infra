package som

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/urlfetch"
	"github.com/luci/luci-go/server/router"

	gerrit "github.com/andygrunwald/go-gerrit"
)

func testGerritHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	c, cancelFunc := context.WithTimeout(c, 60*time.Second)
	defer cancelFunc()

	instance := "https://chromium-review.googlesource.com/"
	httpc := &http.Client{Transport: urlfetch.Get(c)}
	client, _ := gerrit.NewClient(instance, httpc)
	client.Authentication.SetCookieAuth("o",
		"git-seanmccullough.chromium.org=1/562ZUgpV5vrVpeHOFiEfOemmAimKAj2cKkO_nK6h9Lla-ydPA-taf1b8Db_z3cMf")
	// chromium.googlesource.com,FALSE,/,TRUE,2147483647,o,git-seanmccullough.chromium.org=1/562ZUgpV5vrVpeHOFiEfOemmAimKAj2cKkO_nK6h9Lla-ydPA-taf1b8Db_z3cMf

	//self, _, _ := client.Accounts.GetAccount("self")

	v, _, err := client.Config.GetVersion()

	fmt.Fprintf(w, "Version: %s\n", v)
	fmt.Fprintf(w, "err: %v\n", err)

	self, _, err := client.Accounts.GetAccount("self")

	fmt.Fprintf(w, "err: %v\n", err)
	fmt.Fprintf(w, "Username: %s\n", self.Name)

	// This is really slow.
	/*
		p, _, err := client.Projects.ListProjects(nil)
		fmt.Fprintf(w, "err: %v\n", err)
		for k, _ := range *p {
			fmt.Fprintf(w, "project: %+v\n", k)
		}

	*/
	//projectName := "chromium/src"
	if false {
		q := &gerrit.QueryChangeOptions{
			QueryOptions: gerrit.QueryOptions{
				Query: []string{
					"owner:self",
					//				`"This reverts commit 01d689a5f87b19f473ab517a7b167320ffdc80be."`,
				},
			},
		}

		changes, _, err := client.Changes.QueryChanges(q)
		fmt.Fprintf(w, "err: %v\n", err)
		for _, c := range *changes {
			fmt.Fprintf(w, "change: %v\n", c)
		}
	}

	// TODO: get this to work.
	if true {
		//project, branch, subject, status and topic
		changeInput := &gerrit.ChangeInput{
			Project: "infra/infra",
			Branch:  "master",
			Subject: "testsubject",
			//Status:  "NEW",
			//Topic:   "testtopic",
		}
		change, resp, err := client.Changes.CreateChange(changeInput)
		fmt.Fprintf(w, "change: %v\n", change)
		fmt.Fprintf(w, "resp: %+v\n", resp)
		fmt.Fprintf(w, "err: %v\n", err)
		responseData, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			fmt.Fprintf(w, "err: %v\n", err)
		} else {
			fmt.Fprintf(w, "resp.Body: %+v\n", string(responseData))
		}
	}

	change, _, err := client.Changes.GetChange("477470", &gerrit.ChangeOptions{
		AdditionalFields: []string{"ALL_REVISIONS", "ALL_FILES"},
	})
	fmt.Fprintf(w, "change: %+v\n", change)
	fmt.Fprintf(w, "err: %v\n", err)

	ci := &gerrit.CommentInput{
		Path:  "go/src/infra/appengine/sheriff-o-matic/som/main.go",
		Line:  13,
		Range: gerrit.CommentRange{
		//			StartLine: 426,
		//EndLine:   426, // Required, but not documented as such :(
		},
		Message: "another comment posted via API",
		Side:    "REVISION",
	}
	commentInfo, resp, err := client.Changes.CreateDraft("477470", "9ec5b9b7f28a013789e762694326db3df739569b", ci)
	fmt.Fprintf(w, "commentInfo: %v\n", commentInfo)
	fmt.Fprintf(w, "err: %v\n", err)
	responseData, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(w, "err: %v\n", err)
	} else {
		fmt.Fprintf(w, "resp.Body: %+v\n", string(responseData))
	}

	// TODO: try changing this client lib to actually post the content.
	resp, err = client.Changes.ChangeFileContentInChangeEdit("477470", "go/src/infra/appengine/sheriff-o-matic/som/main.go")
	fmt.Fprintf(w, "commentInfo: %v\n", commentInfo)
	fmt.Fprintf(w, "err: %v\n", err)
	responseData, err = ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(w, "err: %v\n", err)
	} else {
		fmt.Fprintf(w, "resp.Body: %+v\n", string(responseData))
	}

}
