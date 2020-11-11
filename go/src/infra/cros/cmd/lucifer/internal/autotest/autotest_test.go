package autotest

import (
	"bytes"
	"reflect"
	"testing"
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
	if !reflect.DeepEqual(s, exp) {
		t.Errorf("Got %#v, expected %#v", s, exp)
	}
}

func TestCombineExecPath(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		c    Config
		path string
		out  string
	}{
		{
			"labpack is empty",
			Config{
				AutotestDir: "/bin/autotest",
				LabpackDir:  "",
			},
			"/sub_path",
			"/bin/autotest/sub_path",
		},
		{
			"labpack has value",
			Config{
				AutotestDir: "/bin/autotest",
				LabpackDir:  "/bin/labpack",
			},
			"/sub_path",
			"/bin/labpack/sub_path",
		},
	}
	for _, c := range cases {
		get := combineExecPath(c.c, c.path)
		if get != c.out {
			t.Errorf("Unexpected result %s. %q != %q", c.name, get, c.out)
		}
	}
}
