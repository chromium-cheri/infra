// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"os"
	"sort"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

type TestConfigFlag struct {
	DefaultConfigFlag

	OutputWriter io.Writer

	OptionName string

	S string
	I int
	B bool
}

func (cf *TestConfigFlag) GetOutput() io.Writer {
	return cf.OutputWriter
}

func (cf *TestConfigFlag) NewOption(name, description string) Option {
	o := NewFlagOption(name, description, nil)
	flags := o.GetFlags()
	flags.StringVar(&cf.S, "string-var", "", "A string variable.")
	flags.IntVar(&cf.I, "int-var", 123, "An integer variable.")
	flags.BoolVar(&cf.B, "bool-var", false, "A boolean variable.")

	// Set our option name.
	o.AfterParse = func() error {
		cf.OptionName = name
		return nil
	}
	return o
}

// A basic HelpItem implementation for testing.
type TestHelpItem struct {
	Pinned      bool
	Name        string
	Description string
}

// Implements HelpItem.
func (hi *TestHelpItem) IsPinned() bool {
	return hi.Pinned
}

// Implements HelpItem.
func (hi *TestHelpItem) GetName() string {
	return hi.Name
}

// Implements HelpItem.
func (hi *TestHelpItem) GetDescription() string {
	return hi.Description
}

// A Writer implementation that controllably fails.
type FailWriter struct {
	Max   int   // When failing, never "write" more than this many bytes.
	Error error // The error to return when used to write.
}

// Implements io.Writer.
func (w *FailWriter) Write(data []byte) (int, error) {
	size := len(data)
	if w.Error != nil && size > w.Max {
		size = w.Max
	}
	return size, w.Error
}

func Test_Flags(t *testing.T) {
	Convey("Given empty Flags", t, func() {
		cf := new(TestConfigFlag)

		Convey("Its option list should be empty", func() {
			So(GetOptionNames(cf), ShouldResemble, []string{})
		})

		Convey(`Parsing an option spec with an empty option value should fail.`, func() {
			So(Parse(cf, `,params`), ShouldNotBeNil)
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
	Convey(`A HelpOption`, t, func() {
		opt := HelpOption(nil, nil)
		Convey(`Should not have configurable flags.`, func() {
			So(opt.GetFlags(), ShouldBeNil)
		})
	})

	Convey(`A 'DefaultConfigFlag' instance`, t, func() {
		cf := new(DefaultConfigFlag)

		Convey(`Uses os.Stderr for output.`, func() {
			So(cf.GetOutput(), ShouldEqual, os.Stderr)
		})

		Convey(`Configured with a simple FlagOption with flags`, func() {
			opt := FlagOption{
				Name:        "foo",
				Description: "An option, 'foo'.",
			}
			opt.Flags.String("bar", "", "An option, 'bar'.")
			cf.Options = []Option{&opt}

			Convey(`Should successfully parse "foo" with no flags.`, func() {
				So(Parse(cf, `foo`), ShouldBeNil)
			})

			Convey(`Should successfully parse "foo" with a "bar" flag.`, func() {
				So(Parse(cf, `foo,bar="Hello!"`), ShouldBeNil)
			})

			Convey(`Should fail to parse a non-existent flag.`, func() {
				So(Parse(cf, `foo,baz`), ShouldNotBeNil)
			})

			Convey(`Should fail to parse if the flag's AfterParse function fails.`, func() {
				opt.AfterParse = func() error {
					return errors.New("FAIL!")
				}
				So(Parse(cf, `foo`), ShouldNotBeNil)
			})
		})
	})

	Convey(`Given a TestConfigFlag configured with 'nil' outupt.`, t, func() {
		cf := new(TestConfigFlag)

		Convey(`its default output should be os.Stderr`, func() {
			So(getOutput(cf), ShouldEqual, os.Stderr)
		})
	})

	Convey("Given Flags with two options, one of which is 'help'", t, func() {
		var afterFuncCalled bool
		var buf bytes.Buffer
		cf := new(TestConfigFlag)
		cf.OutputWriter = &buf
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
			buf.Reset()
		})

		Convey("Should print a correct help string", func() {
			err := PrintHelp(cf)
			So(err, ShouldBeNil)

			So(buf.String(), ShouldEqual, correctHelpString)
		})

		Convey(`Should fail to print a help string when the writer fails.`, func() {
			w := new(FailWriter)
			w.Error = errors.New("FAIL!")
			cf.OutputWriter = w
			So(PrintHelp(cf), ShouldNotBeNil)
		})

		Convey(`Should parse a request for a specific option's help string.`, func() {
			err := Parse(cf, `help,foo`)
			So(err, ShouldBeNil)

			Convey(`And should print help for that option.`, func() {
				correctOptionHelpString := `Help for 'foo': Test option 'foo'.
  -bool-var=false: A boolean variable.
  -int-var=123: An integer variable.
  -string-var="": A string variable.
`
				So(buf.String(), ShouldEqual, correctOptionHelpString)
			})
		})

		Convey("Should parse the 'help' option", func() {
			err := Parse(cf, `help`)
			So(err, ShouldBeNil)

			Convey("Should print the correct help string in response.", func() {
				So(buf.String(), ShouldEqual, correctHelpString)
			})

			Convey("Should call the 'afterFunc' function.", func() {
				So(afterFuncCalled, ShouldEqual, true)
			})
		})

		Convey("Should parse 'help,junk=1'", func() {
			err := Parse(cf, `help,junk=1`)
			So(err, ShouldBeNil)

			Convey(`Should notify the user that "junk=1" is not an option.`, func() {
				So(buf.String(), ShouldEqual, "Unknown option 'junk=1'\n")
			})

			Convey("Should call the 'afterFunc' function.", func() {
				So(afterFuncCalled, ShouldEqual, true)
			})
		})
	})
}

func Test_HelpItemSlice(t *testing.T) {
	Convey(`Given a slice of TestHelpItem instances`, t, func() {
		items := helpItemSlice{
			&TestHelpItem{
				Name:        "a",
				Description: "An unpinned help item",
				Pinned:      false,
			},
			&TestHelpItem{
				Name:        "b",
				Description: "Another unpinned help item",
				Pinned:      false,
			},
			&TestHelpItem{
				Name:        "c",
				Description: "A pinned help item",
				Pinned:      true,
			},
			&TestHelpItem{
				Name:        "d",
				Description: "Another pinned help item",
				Pinned:      true,
			},
		}
		sort.Sort(items)

		Convey(`The items should be sorted: c, b, a, b`, func() {
			var names []string
			for _, item := range items {
				names = append(names, item.GetName())
			}
			So(names, ShouldResemble, []string{"c", "d", "a", "b"})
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
