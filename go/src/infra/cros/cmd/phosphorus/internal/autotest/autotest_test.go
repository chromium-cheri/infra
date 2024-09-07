package autotest

import (
	"bytes"
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestWriteKeyvals(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	m := map[string]string{
		"foo": "bar",
	}
	err := WriteKeyvals(&b, m)
	if err != nil {
		t.Errorf("WriteKeyvals returned error: %+v", err)
	}
	exp := "foo=bar\n"
	s := b.String()
	assert.That(t, s, should.Match(exp))
}
