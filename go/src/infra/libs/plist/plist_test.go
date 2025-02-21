package plist

import (
	"encoding/xml"
	"testing"

	"go.chromium.org/luci/common/testing/typed"
)

func TestStringToPlist(t *testing.T) {
	t.Parallel()

	plist, err := StringToPList(`<plist><string>hi</string></plist>`)
	if err != nil {
		t.Error(err)
	}

	want := &PList{}
	want.XMLName = xml.Name{Local: "plist"}
	want.String = []string{"hi"}

	if diff := typed.Got(plist).Want(want).Diff(); diff != "" {
		t.Errorf("unexpected diff (-want +got): %s", diff)
	}
}
