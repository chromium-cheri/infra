package analysis

import (
	"fmt"
	"net/http"

	"golang.org/x/net/context"
	"golang.org/x/net/context/ctxhttp"

	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/retry"

	"infra/appengine/luci-migration/bbutil/buildset"
	"io"
	"io/ioutil"
)

type patchSetAbsenceChecker func(context.Context, *http.Client, *buildset.BuildSet) (bool, error)

// patchsetAbsent returns true if the patchset referenced by bs does not exist.
// Otherwise false.
func patchSetAbsent(c context.Context, h *http.Client, bs *buildset.BuildSet) (bool, error) {
	if bs == nil || bs.Rietveld == nil {
		return false, nil
	}
	url := fmt.Sprintf("https://%s/api/%d/%d", bs.Rietveld.Hostname, bs.Rietveld.Issue, bs.Rietveld.Patchset)
	absent := false
	err := retry.Retry(c, retry.Default, func() error {
		res, err := ctxhttp.Get(c, h, url)
		switch {
		case err != nil:
			return errors.WrapTransient(err)
		case err == nil:
			io.Copy(ioutil.Discard, res.Body) // ensure connection can be reused
			res.Body.Close()
			fallthrough
		case res.StatusCode == http.StatusNotFound:
			absent = true
			return nil
		case res.StatusCode == http.StatusOK:
			return nil
		case res.StatusCode < 500:
			return fmt.Errorf("HTTP %d", res.StatusCode)
		default:
			return errors.WrapTransient(fmt.Errorf("HTTP %d", res.StatusCode))
		}
	}, nil)
	return absent, err
}
