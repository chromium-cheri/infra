package repoimport

import (
	"context"
	"errors"
	"infra/appengine/cr-rev/common"
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestController(t *testing.T) {
	Convey("No errors", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		Convey("one repo", func() {
			ctx = setImporterFactory(ctx, newFakeImporter)
			repo := common.GitRepository{}
			called := 0
			ctx = SetFakeRunCallback(ctx, repo, func() error {
				called++
				cancel()
				return nil
			})
			c := NewController()
			c.Index(repo)
			c.Start(ctx)
			So(called, ShouldEqual, 1)
		})

		Convey("two repos", func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			ctx = setImporterFactory(ctx, newFakeImporter)
			repo1 := common.GitRepository{Name: "foo"}
			repo2 := common.GitRepository{Name: "bar"}
			called := 0
			ctx = SetFakeRunCallback(ctx, repo1, func() error {
				called++
				return nil
			})
			ctx = SetFakeRunCallback(ctx, repo2, func() error {
				called++
				cancel()
				return nil
			})
			c := NewController()
			c.Index(repo1)
			c.Index(repo2)
			c.Start(ctx)
			So(called, ShouldEqual, 2)
		})
	})

	Convey("With errors", t, func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		Convey("one repo", func() {
			ctx = setImporterFactory(ctx, newFakeImporter)
			repo := common.GitRepository{}
			called := 0
			ctx = SetFakeRunCallback(ctx, repo, func() error {
				called++
				cancel()
				return errors.New("error")
			})
			c := NewController()
			c.Index(repo)
			c.Start(ctx)
			So(called, ShouldEqual, 1)
		})

		Convey("two repos", func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			ctx = setImporterFactory(ctx, newFakeImporter)
			repo1 := common.GitRepository{Name: "foo"}
			repo2 := common.GitRepository{Name: "bar"}
			called := 0
			ctx = SetFakeRunCallback(ctx, repo1, func() error {
				called++
				return errors.New("error foo")
			})
			ctx = SetFakeRunCallback(ctx, repo2, func() error {
				called++
				cancel()
				return nil
			})
			c := NewController()
			c.Index(repo1)
			c.Index(repo2)
			c.Start(ctx)
			So(called, ShouldEqual, 2)
		})
	})
}
