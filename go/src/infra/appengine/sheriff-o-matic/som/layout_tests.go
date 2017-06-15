package som

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"time"

	"golang.org/x/net/context"

	te "infra/libs/testexpectations"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/server/router"

	gerrit "github.com/andygrunwald/go-gerrit"
)

type shortExp struct {
	FileName     string
	LineNumber   int
	TestName     string
	Bugs         []string
	Modifiers    []string
	Expectations []string
}

type byTestName []*shortExp

func (a byTestName) Len() int           { return len(a) }
func (a byTestName) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }
func (a byTestName) Less(i, j int) bool { return a[i].TestName < a[j].TestName }

// GetLayoutTestsHandler returns a JSON summary of webkit layout tests and
// their expected results.
func GetLayoutTestsHandler(ctx *router.Context) {
	c, w := ctx.Context, ctx.Writer
	c, cancelFunc := context.WithTimeout(c, 60*time.Second)
	defer cancelFunc()

	fs, err := te.LoadAll(c)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	res := []*shortExp{}
	for _, f := range fs.Files {
		for _, e := range f.Expectations {
			if e.TestName != "" {
				res = append(res, &shortExp{
					FileName:     f.Path,
					LineNumber:   e.LineNumber + 1,
					Bugs:         e.Bugs,
					TestName:     e.TestName,
					Modifiers:    e.Modifiers,
					Expectations: e.Expectations,
				})
			}
		}
	}

	sort.Sort(byTestName(res))

	b, err := json.Marshal(res)
	if err != nil {
		errStatus(c, w, http.StatusInternalServerError, err.Error())
		return
	}

	fmt.Fprintf(w, "%v\n", string(b))
}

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
