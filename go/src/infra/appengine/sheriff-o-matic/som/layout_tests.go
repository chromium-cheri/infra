package som

import (
	//"bytes"
	"fmt"
	"net/http"
	//"strings"
	"time"

	"golang.org/x/net/context"

	te "infra/libs/testexpectations"
	//"infra/monitoring/client"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/server/router"

	gerrit "github.com/andygrunwald/go-gerrit"
)

// Params should be:
// - list of test names
// - new bugs, new modifiers, new expectations for each test_name
// Handler needs to:
// - idenfity which Expectation file(s) to edit based only on the test name.
// - pick a reviewer to assign or TBR
// - change the Expectation lines
// - create the CL with the edits, reviewer, message
// - [create an annotation for the alert saying there are CLs pending]
// - return CL information to be displayed in the client
func editLayoutTestsHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	c, cancelFunc := context.WithTimeout(c, 60*time.Second)
	defer cancelFunc()

	// Input should be a list of {test names, expected results}
	tree := "chromium"

	q := datastore.NewQuery("Tree")
	trees := []*Tree{}
	var err error
	err = datastore.GetAll(c, q, &trees)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	project := ""
	instanceURL := ""
	for _, t := range trees {
		if t.Name == tree {
			project = t.GerritProject
			instanceURL = t.GerritInstance
			break
		}
	}

	client, err := getGerritClient(c, instanceURL)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	fs, err := te.LoadAll(c)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	newExp := &te.ExpectationStatement{
		TestName:     "test name",
		Modifiers:    []string{"None"},
		Expectations: []string{"None"},
	}

	if err := fs.UpdateExpectation(newExp); err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	/*	// Now edit it. For now, just re-generate the whole file.
		newContent := []string{}
		for _, s := range stmts {
			newContent = append(newContent, s.String())
		}

		fileContents := map[string]string{
			"third_party/WebKit/LayoutTests/TestExpectations": strings.Join(newContent, "\n"),
		}
	*/

	fileContents := fs.ToCL()

	changeID, err := createCL(client, project, "master", "[SoM] generated CL", fileContents)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	res, _, err := client.Changes.AddReviewer(changeID, &gerrit.ReviewerInput{
		Reviewer: "seanmccullough@chromium.org",
	})
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
	}

	fmt.Fprintf(w, "\nID: %s\nAddReviwerResponse: %+v\n", changeID, res)

	_, err = client.Changes.PublishDraftChange(changeID, "NONE")
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

}
