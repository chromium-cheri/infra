package gs

import (
	"io"
	"io/ioutil"
	"strings"
	"testing"

	"cloud.google.com/go/storage"
	"github.com/google/go-cmp/cmp"
	"go.chromium.org/luci/common/gcloud/gs"
)

func TestGetReader(t *testing.T) {
	reader, err := GetReader(
		&fakeGsClient{
			content: "b",
		},
		"a",
		0,
	)
	if err != nil {
		t.Error(err)
	}
	if diff := cmp.Diff("b", readString(reader)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func readString(reader io.Reader) string {
	out, err := ioutil.ReadAll(reader)
	if err != nil {
		return ""
	}
	return string(out)
}

type fakeGsClient struct {
	content string
}

func (f *fakeGsClient) Attrs(p gs.Path) (*storage.ObjectAttrs, error) {
	panic("Attrs")
}

func (f *fakeGsClient) Close() error {
	panic("Close")
}

func (f *fakeGsClient) Delete(p gs.Path) error {
	panic("Delete")
}

func (f *fakeGsClient) NewReader(p gs.Path, offset int64, length int64) (io.ReadCloser, error) {
	return ioutil.NopCloser(strings.NewReader(f.content)), nil
}

func (f *fakeGsClient) NewWriter(p gs.Path) (gs.Writer, error) {
	panic("NewWriter")
}

func (f *fakeGsClient) Rename(src gs.Path, dst gs.Path) error {
	panic("Rename")
}
