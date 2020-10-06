package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

func TestIndexPackInitialization(t *testing.T) {
	Convey("Create index pack", t, func() {
		ctx := context.Background()
		tmpdir, err := ioutil.TempDir("", "")
		if err != nil {
			t.Fatal(err)
		}
		//defer os.RemoveAll(tmpdir)
		kzipPath := filepath.Join(tmpdir, "out.kzip")
		fmt.Printf(kzipPath)

		Convey("Initialize indexPack struct", func() {
			ip := newIndexPack(ctx, kzipPath, "root", "compdb", "gn", "javakzips", "corpus", "buildconfig", "src/out", false)

			Convey("Kzip should be created with proper directory structure", func() {
				_, err = os.Stat(ip.outputFile)
				So(err, ShouldEqual, nil)

			})
		})
	})
}
