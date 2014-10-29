// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	"bytes"
	"flag"
	. "github.com/smartystreets/goconvey/convey"
	"io"
	"testing"
)

type TestConfigFlag struct {
	DefaultConfigFlag

	OutBuffer bytes.Buffer
	ErrBuffer bytes.Buffer

	OptionName string

	S string
	I int
	B bool
}

func (cf *TestConfigFlag) GetOut() io.Writer {
	return &cf.OutBuffer
}

func (cf *TestConfigFlag) GetErr() io.Writer {
	return &cf.ErrBuffer
}

func (cf *TestConfigFlag) NewOption(name, description string) Option {
	o := &FlagOption{Name: name, Description: description}
	o.Flags.StringVar(&cf.S, "string-var", "", "A string variable.")
	o.Flags.IntVar(&cf.I, "int-var", 123, "An integer variable.")
	o.Flags.BoolVar(&cf.B, "bool-var", false, "A boolean variable.")

	// Set our option name.
	o.AfterParse = func() error {
		cf.OptionName = name
		return nil
	}
	return o
}

func Test_Flags(t *testing.T) {
	Convey("Given empty Flags", t, func() {
		cf := new(TestConfigFlag)

		Convey("Its option list should be empty", func() {
			So(GetOptionNames(cf), ShouldResemble, []string{})
		})
	})

	Convey("Given Flags with two option values", t, func() {
		cf := new(TestConfigFlag)
		cf.Options = []Option{
			cf.NewOption("foo", "Test option 'foo'."),
			cf.NewOption("bar", "Test option 'bar'."),
		}

		Convey("Its option list should be: ['foo', 'bar'].", func() {
			So(GetOptionNames(cf), ShouldResemble, []string{"foo", "bar"})
		})

		Convey(`When parsing 'foo,string-var="hello world"'`, func() {
			err := Parse(cf, `foo,string-var="hello world",bool-var=true`)
			So(err, ShouldBeNil)

			Convey("The option, 'foo', should be selected.", func() {
				So(cf.OptionName, ShouldEqual, "foo")
			})

			Convey(`The value of 'string-var' should be, "hello world".`, func() {
				So(cf.S, ShouldEqual, "hello world")
			})

			Convey(`The value of 'int-var' should be default (123)".`, func() {
				So(cf.I, ShouldEqual, 123)
			})

			Convey(`The value of 'bool-var' should be "true".`, func() {
				So(cf.B, ShouldEqual, true)
			})
		})
	})
}

func Test_FlagsHelp(t *testing.T) {
	Convey("Given Flags with two options, one of which is 'help'", t, func() {
		var afterFuncCalled bool
		cf := new(TestConfigFlag)
		cf.Options = []Option{
			HelpOption(cf, func() {
				afterFuncCalled = true
			}),
			cf.NewOption("foo", "Test option 'foo'."),
		}

		correctHelpString := `
help  Displays this help message. Can be run as "help,<option>" to display help for an option.
foo   Test option 'foo'.
`

		Reset(func() {
			afterFuncCalled = false
			cf.ErrBuffer.Reset()
		})

		Convey("Should print a correct help string", func() {
			err := PrintHelp(cf)
			So(err, ShouldBeNil)

			So(cf.ErrBuffer.String(), ShouldEqual, correctHelpString)
		})

		Convey("Should parse the 'help' option", func() {
			err := Parse(cf, `help`)
			So(err, ShouldBeNil)

			Convey("Should print the correct help string in response.", func() {
				So(cf.ErrBuffer.String(), ShouldEqual, correctHelpString)
			})

			Convey("Should call the 'afterFunc' function.", func() {
				So(afterFuncCalled, ShouldEqual, true)
			})
		})

		Convey("Should parse 'help,junk=1'", func() {
			err := Parse(cf, `help,junk=1`)
			So(err, ShouldBeNil)

			Convey(`Should notify the user that "junk=1" is not an option.`, func() {
				So(cf.ErrBuffer.String(), ShouldEqual, "Unknown option 'junk=1'\n")
			})

			Convey("Should call the 'afterFunc' function.", func() {
				So(afterFuncCalled, ShouldEqual, true)
			})
		})
	})
}

func Test_FlagsLoadThroughGoFlags(t *testing.T) {
	Convey("Given a ConfigFlag with one option, 'foo'", t, func() {
		cf := new(TestConfigFlag)
		cf.Options = []Option{
			cf.NewOption("foo", "Test option 'foo'."),
		}

		Convey("When configured as an output to a Go flag.ConfigFlag", func() {
			gcf := new(flag.FlagSet)
			gcf.Var(cf, "option", "Single line option")

			Convey(`Should parse '-option foo,string-var="hello world",int-var=1337'`, func() {
				err := gcf.Parse([]string{"-option", `foo,string-var="hello world",int-var=1337"`})
				So(err, ShouldBeNil)

				Convey("Should parse out 'foo' as the option", func() {
					So(cf.OptionName, ShouldEqual, "foo")
				})

				Convey(`Should parse out 'string-var' as "hello world".`, func() {
					So(cf.S, ShouldEqual, "hello world")
				})

				Convey(`Should parse out 'int-var' as '1337'.`, func() {
					So(cf.I, ShouldEqual, 1337)
				})
			})

			Convey(`When parsing 'bar'`, func() {
				err := gcf.Parse([]string{"-option", "bar"})
				So(err, ShouldNotBeNil)
			})
		})
	})
}
