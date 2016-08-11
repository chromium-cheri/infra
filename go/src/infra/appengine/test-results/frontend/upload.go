package frontend

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/net/context"

	"github.com/luci/gae/service/datastore"
	"github.com/luci/luci-go/server/router"

	"infra/appengine/test-results/model"
)

type contextKey int

const uploadContextKey = contextKey(0)

// UploadParams represents multipart form values in a
// TestFile upload request.
type UploadParams struct {
	Master, DeprMaster, Builder, TestType string
}

// GetUploadParams returns the UploadParams from the context if
// present or nil otherwise.
func GetUploadParams(c context.Context) *UploadParams {
	if v := c.Value(uploadContextKey); v != nil {
		return v.(*UploadParams)
	}
	return nil
}

// SetUploadParams returns a new context the supplied UploadParams.
func SetUploadParams(c context.Context, p *UploadParams) context.Context {
	return context.WithValue(c, uploadContextKey, p)
}

// StatusError is an error with HTTP status code.
type StatusError interface {
	error
	StatusCode() int
}

var _ StatusError = statusError{}

type statusError struct {
	error
	code int
}

func (se statusError) StatusCode() int {
	return se.code
}

func (se *statusError) MarshalJSON() ([]byte, error) {
	m := map[string]interface{}{}

	if se == nil || se.error == nil {
		return json.Marshal(m)
	}

	m["error"] = se.Error()
	m["status"] = se.code
	return json.Marshal(m)
}

func cleanTestType(test string) string {
	patched := false
	if strings.Contains(test, " (with patch)") {
		patched = true
		test = strings.Replace(test, " (with patch)", "", 1)
	}
	if strings.HasPrefix(test, "Instrumentation test ") {
		test = test[len("Instrumentation test "):]
	}
	if i := strings.Index(test, " "); i != -1 {
		test = test[:i]
	}
	if !patched {
		return test
	}
	return test + " (with patch)"
}

// ParseUploadForm is middleware that verifies and adds values from
// the incoming multipart from to the context.
func ParseUploadForm(ctx *router.Context, next router.Handler) {
	w, r := ctx.Writer, ctx.Request
	const _1M = 1 << 20

	if err := r.ParseMultipartForm(_1M); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	u := &UploadParams{}

	if v := r.MultipartForm.Value["master"]; len(v) > 0 {
		if m := model.MasterByName(v[0]); m != nil {
			u.Master = m.Identifier
			u.DeprMaster = v[0]
		} else {
			u.Master = v[0]
		}
	}

	if v := r.MultipartForm.Value["builder"]; len(v) > 0 {
		u.Builder = v[0]
	} else {
		http.Error(w, "missing builder", http.StatusBadRequest)
		return
	}

	if v := r.MultipartForm.Value["testtype"]; len(v) > 0 {
		u.TestType = cleanTestType(v[0])
	}

	if _, ok := r.MultipartForm.File["file"]; !ok {
		http.Error(w, "missing file", http.StatusBadRequest)
		return
	}

	ctx.Context = SetUploadParams(ctx.Context, u)
	next(ctx)
}

// UploadHandler is the HTTP handler for model.TestFile upload
// requests.
func UploadHandler(ctx *router.Context) {
	c, w, r := ctx.Context, ctx.Writer, ctx.Request
	fileheaders := r.MultipartForm.File["file"]

	for _, fh := range fileheaders {
		err := doFileUpload(c, fh)

		if err != nil {
			code := http.StatusInternalServerError
			if se, ok := err.(StatusError); ok {
				code = se.StatusCode()
			}
			http.Error(w, err.Error(), code)
			return
		}
	}

	io.WriteString(w, "OK")
}

func doFileUpload(c context.Context, fh *multipart.FileHeader) error {
	file, err := fh.Open()
	if err != nil {
		return statusError{err, http.StatusInternalServerError}
	}
	defer file.Close()

	switch fh.Filename {
	case "incremental_results.json":
		var incr model.AggregateResult
		if err := json.NewDecoder(file).Decode(&incr); err != nil {
			return statusError{err, http.StatusBadRequest}
		}
		return updateIncremental(c, &incr)

	case "full_results.json":
		return updateFullResults(c, file)

	default:
		return uploadTestFile(c, file, fh.Filename)
	}
}

// uploadTestFile creates a new TestFile from the values in context
// and supplied data, and puts it to the datastore.
func uploadTestFile(c context.Context, data io.Reader, filename string) error {
	var buf bytes.Buffer
	tee := io.TeeReader(data, &buf)

	aux := struct {
		N string `json:"build_number,omitempty"`
	}{}

	dec := json.NewDecoder(tee)
	if err := dec.Decode(&aux); err != nil {
		return statusError{err, http.StatusInternalServerError}
	}

	bn := 0

	if aux.N != "" {
		n, err := strconv.Atoi(aux.N)
		if err != nil {
			return statusError{errors.New("invalid build_number"), http.StatusBadRequest}
		}
		bn = n
	}

	p := GetUploadParams(c)
	tf := model.TestFile{
		Master:      p.Master,
		Builder:     p.Builder,
		TestType:    p.TestType,
		BuildNumber: model.BuildNum(bn),
		Name:        filename,
		Data:        io.MultiReader(&buf, dec.Buffered()),
	}
	if err := tf.PutData(c); err != nil {
		return statusError{err, http.StatusInternalServerError}
	}
	return nil
}

// updateFullResults puts the supplied data as "full_results.json"
// to the datastore, and updates corresponding "results.json" and
// "results-small.json" files in the datastore.
//
// The supplied data should unmarshal into model.FullResults.
// Otherwise, an error is returned.
func updateFullResults(c context.Context, data io.Reader) error {
	buf := &bytes.Buffer{}
	tee := io.TeeReader(data, buf)
	dec := json.NewDecoder(tee)

	var f model.FullResult
	if err := dec.Decode(&f); err != nil {
		return statusError{err, http.StatusBadRequest}
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 2)

	wg.Add(1)
	go func() {
		defer wg.Done()
		errCh <- uploadTestFile(
			c, io.MultiReader(buf, dec.Buffered()), "full_results.json",
		)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		incr, err := f.AggregateResult()
		if err != nil {
			errCh <- statusError{err, http.StatusBadRequest}
			return
		}
		errCh <- updateIncremental(c, &incr)
	}()

	wg.Wait()
	close(errCh)
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}

// updateIncremental gets "results.json" and "results-small.json"
// for values in context, merges incr into them, and puts the updated
// files to the datastore.
func updateIncremental(c context.Context, incr *model.AggregateResult) error {
	u := GetUploadParams(c)
	p := model.TestFileParams{
		Master:   u.Master,
		Builder:  u.Builder,
		TestType: u.TestType,
	}
	errCh := make(chan error, 2)
	wg := sync.WaitGroup{}

	return datastore.Get(c).RunInTransaction(func(c context.Context) error {
		wg.Add(1)
		go func(p model.TestFileParams) {
			defer wg.Done()
			p.Name = "results_small.json"
			tf, err := getTestFileAlt(c, p, u.DeprMaster)
			if err != nil {
				errCh <- statusError{err, http.StatusInternalServerError}
				return
			}
			errCh <- updateAggregate(c, tf, incr, model.ResultsSmallSize)
		}(p)

		wg.Add(1)
		go func(p model.TestFileParams) {
			defer wg.Done()
			p.Name = "results.json"
			tf, err := getTestFileAlt(c, p, u.DeprMaster)
			if err != nil {
				errCh <- statusError{err, http.StatusInternalServerError}
				return
			}
			errCh <- updateAggregate(c, tf, incr, model.ResultsSize)
		}(p)

		wg.Wait()
		close(errCh)

		// Prioritize returning http.StatusInternalServerError status
		// errors over other errors.
		var e error
		for err := range errCh {
			se, ok := err.(StatusError)
			if ok && se.StatusCode() == http.StatusInternalServerError {
				return se
			}
			e = err
		}
		return e
	}, &datastore.TransactionOptions{XG: true})
}

// updateAggregate merges incr into the given tf and puts the updated
// tf to the datastore. tf.Data should unmarshal into
// model.AggregateResult, otherwise an error is returned.
func updateAggregate(c context.Context, tf *model.TestFile, incr *model.AggregateResult, size int) error {
	if tf.Data == nil {
		if err := tf.GetData(c); err != nil {
			return statusError{err, http.StatusInternalServerError}
		}
	}

	var results model.AggregateResult

	if err := json.NewDecoder(tf.Data).Decode(&results); err != nil {
		return statusError{err, http.StatusInternalServerError}
	}

	if err := results.Merge(incr); err != nil {
		switch err {
		case model.ErrBuilderConflict:
			return statusError{err, http.StatusBadRequest}
		case model.ErrBuildNumberConflict:
			return statusError{err, http.StatusConflict}
		default:
			return statusError{err, http.StatusInternalServerError}
		}
	}

	if err := results.Trim(size); err != nil {
		return statusError{err, http.StatusInternalServerError}
	}

	results.Version = model.ResultsVersion
	if results.FailureMap == nil {
		results.FailureMap = model.FailureLongNames
	}

	b := &bytes.Buffer{}
	if err := json.NewEncoder(b).Encode(&results); err != nil {
		return statusError{err, http.StatusInternalServerError}
	}

	tf.Data = b
	if err := tf.PutData(c); err != nil {
		return statusError{err, http.StatusInternalServerError}
	}

	return nil
}

// getTestFileAlt returns the the first TestFile in the datastore for
// a datstore query formed by calling p.Query().
//
// The function tries to find the first TestFile using p. If no such TestFile
// exists the function sets p.Master to altMaster and tries again. If the file
// is still not found, a new (local) TestFile based on the original p is returned.
//
// If there was a datastore error executing any of the queries, ret==nil
// and err is the corresponding error. If altMaster is empty, the function does
// not perform the additional try. For non-nil ret, ret.Master==p.Master.
func getTestFileAlt(c context.Context, p model.TestFileParams, altMaster string) (ret *model.TestFile, err error) {
	a, err := getFirstTestFile(c, p.Query())
	if err == nil {
		return a, nil
	}

	if _, ok := err.(ErrNoMatches); ok && altMaster == "" {
		return &model.TestFile{
			Master:      p.Master,
			Builder:     p.Builder,
			TestType:    p.TestType,
			BuildNumber: -1,
			Name:        p.Name,
		}, nil
	}

	origMaster := p.Master
	p.Master = altMaster

	a, err = getFirstTestFile(c, p.Query())
	if err == nil {
		a.Master = origMaster
		return a, nil
	}
	if _, ok := err.(ErrNoMatches); ok {
		return &model.TestFile{
			Master:      origMaster,
			Builder:     p.Builder,
			TestType:    p.TestType,
			BuildNumber: -1,
			Name:        p.Name,
		}, nil
	}

	return nil, err
}
