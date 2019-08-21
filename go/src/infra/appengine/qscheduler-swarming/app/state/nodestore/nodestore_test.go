// Copyright 2019 The LUCI Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package nodestore_test

import (
	"testing"
	"time"
	"context"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/appengine/gaetesting"

	"infra/appengine/qscheduler-swarming/app/state/types"
	"infra/appengine/qscheduler-swarming/app/state/nodestore"
)

type nullOperator struct {}

// nullOperator implements nodestore.Operator
var _ nodestore.Operator = nullOperator{}

func (n nullOperator) Modify(_ context.Context,_ *types.QScheduler) error {
	return nil
}

func (n nullOperator) Commit(_ context.Context) error {
	return nil
}

func (n nullOperator) Finish(_ context.Context) {

}

func TestNullOperations(t *testing.T) {
	Convey("Given a testing context with a created entity", t, func() {
		ctx := gaetesting.TestingContext()

		store := nodestore.New("foo-pool")
		err := store.Create(ctx, time.Now())
		So(err, ShouldBeNil)

		Convey("duplicate creation attempts fail.", func() {
			err := store.Create(ctx, time.Now())
			So(err, ShouldNotBeNil)
		})

		Convey("null operations run witout error.", func() {
			err = store.Run(ctx, nullOperator{})
			So(err, ShouldBeNil)

			err = store.Run(ctx, nullOperator{})
			So(err, ShouldBeNil)

			err = store.Run(ctx, nullOperator{})
			So(err, ShouldBeNil)
		})
	})
}
