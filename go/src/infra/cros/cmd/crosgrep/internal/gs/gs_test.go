package gs

import (
	"io"
	"io/ioutil"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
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

func (f *fakeGsClient) NewReader(p string, offset int64, length int64) (io.ReadCloser, error) {
	return ioutil.NopCloser(strings.NewReader(f.content)), nil
}
