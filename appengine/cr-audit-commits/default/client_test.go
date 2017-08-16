package crauditcommits

import (
	"testing"

	"appengine/aetest"

	"commitlog"
)

func TestLogFrom(t *testing.T) {
	// TODO(robertocn): Find out how to place this in commitlog and still
	//	run with `goapp test`.
	// TODO(robertocn): Mock this out so that no actual requests are made.
	ctx, err := aetest.NewContext(&aetest.Options{})
	if err != nil {
		t.Fatal(err)
	}
	r, err := commitlog.LogFrom(
		ctx,
		"https://chromium.googlesource.com/infra/infra/+/master",
		"6277abbd3ecaa7b2586a8797c3d511a30db097c8",
	)
	if err != nil {
		t.Error("Unexpected error when calling LogFrom", err.Error())
		return
	}
	t.Log(r)
}
