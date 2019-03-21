// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package config

import (
	"context"
	"fmt"
	"os"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/config/validation"
)

func readFile(name string) ([]byte, error) {
	var file *os.File
	var stat os.FileInfo
	var err error

	if stat, err = os.Stat(name); err != nil {
		return nil, err
	} else if file, err = os.Open(name); err != nil {
		return nil, err
	}
	defer file.Close()

	max := int64(2096)
	fs := stat.Size()
	if fs > max {
		return nil, errors.New(fmt.Sprintf(
			"%s is too big to load: %d > %d", name, fs, max,
		))
	}
	buf := make([]byte, fs)
	if _, err = file.Read(buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func TestConfigValidator(t *testing.T) {
	t.Parallel()

	Convey("validateConfig works", t, func() {
		cs := "services/arquebus"
		p := "config.cfg"
		ctx := context.Background()
		r := validation.RuleSet{}
		r.Add(cs, p, validateConfig)

		validate := func(n string) error {
			var err error
			var data []byte
			c := validation.Context{Context: ctx}
			c.SetFile(p)

			// read a sample file
			data, err = readFile(fmt.Sprintf("samples/%s.cfg", n))
			So(err, ShouldBeNil)

			// validate
			err = r.ValidateConfig(&c, cs, p, data)
			So(err, ShouldBeNil)
			return c.Finalize()
		}

		Convey("With an empty config", func() {
			result := validate("empty")
			So(result, ShouldBeNil)
		})

		Convey("With a good sample config", func() {
			result := validate("good")
			So(result, ShouldBeNil)
		})

		Convey("With duplicate IDs", func() {
			result := validate("dup_ids")
			So(result, ShouldHaveSameTypeAs, &validation.Error{})
			msg := fmt.Sprintf(
				`in "%s" (assigner a-1): duplicate id`, p,
			)
			So(result.Error(), ShouldEqual, msg)
		})

		Convey("With invalid IDs", func() {
			var result error
			result = validate("inv_ids")
			So(result, ShouldHaveSameTypeAs, &validation.Error{})
			msg := fmt.Sprintf(
				`in "%s" (assigner ): `+
					`invalid id; only lowercase alphabet `+
					`letters and numbers are allowed. `+
					`A hyphen may be placed between `+
					`letters and numbers `+
					`(and 2 other errors)`, p,
			)
			So(result.Error(), ShouldEqual, msg)
		})

		Convey("With missing interval", func() {
			result := validate("missing_interval")
			So(result, ShouldHaveSameTypeAs, &validation.Error{})
			msg := fmt.Sprintf(
				`in "%s" (assigner a-1): missing interval`, p,
			)
			So(result.Error(), ShouldEqual, msg)
		})

		Convey("With missing rotations", func() {
			result := validate("missing_rotations")
			So(result, ShouldHaveSameTypeAs, &validation.Error{})
			msg := fmt.Sprintf(
				`in "%s" (assigner a-1): missing rotations`, p,
			)
			So(result.Error(), ShouldEqual, msg)
		})

		Convey("With missing issue_query", func() {
			result := validate("missing_issue_query")
			So(result, ShouldHaveSameTypeAs, &validation.Error{})
			msg := fmt.Sprintf(
				`in "%s" (assigner a-1): missing `+
					`issue_query (and 2 other errors)`, p,
			)
			So(result.Error(), ShouldEqual, msg)
		})
	})
}
