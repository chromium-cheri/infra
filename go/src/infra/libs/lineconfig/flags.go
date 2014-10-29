// Copyright (c) 2014 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package lineconfig

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"
)

type ConfigFlag interface {
	GetDescription() string
	GetOptions() []Option

	GetOut() io.Writer
	GetErr() io.Writer
}

type DefaultConfigFlag struct {
	Description string
	Options     []Option
}

func (cf *DefaultConfigFlag) GetDescription() string {
	return cf.Description
}

func (cf *DefaultConfigFlag) GetOptions() []Option {
	return cf.Options
}

func (cf *DefaultConfigFlag) GetOut() io.Writer {
	return os.Stdout
}

func (cf *DefaultConfigFlag) GetErr() io.Writer {
	return os.Stderr
}

func (cf *DefaultConfigFlag) Set(value string) error {
	return Parse(cf, value)
}

func (cf *DefaultConfigFlag) String() string {
	return strings.Join(GetOptionNames(cf), ",")
}

type HelpItem interface {
	IsPinned() bool
	GetName() string
	GetDescription() string
}

type helpItemSlice []HelpItem

// Implement sort.Interface
func (s helpItemSlice) Len() int {
	return len(s)
}

// Implement sort.Interface
func (s helpItemSlice) Less(i, j int) bool {
	// Pinned items are always less than unpinned items.
	if s[i].IsPinned() {
		if !s[j].IsPinned() {
			return true
		}
	} else if s[j].IsPinned() {
		return false
	}

	return s[i].GetName() < s[j].GetName()
}

// Implement sort.Interface
func (s helpItemSlice) Swap(i, j int) {
	s[i], s[j] = s[j], s[i]
}

type GenericHelpItem struct {
	Name        string
	Description string
}

func (hi *GenericHelpItem) GetName() string {
	return hi.Name
}

func (hi *GenericHelpItem) GetDescription() string {
	return hi.Description
}

// A single supported option. Multiple options will be registered with a ConfigFlag, which will instantiate
// the selected option and run its configuration against the remaining supplied parameters.
type Option interface {
	HelpItem
	GetFlags() *flag.FlagSet

	Run(string) error
}

type AfterParseFunc func() error

type FlagOption struct {
	LineConfig

	Name        string
	Description string

	AfterParse AfterParseFunc
}

func NewFlagOption(name, description string, afterParse AfterParseFunc) *FlagOption {
	return &FlagOption{
		Name:        name,
		Description: description,
		AfterParse:  afterParse,
	}
}

func (o *FlagOption) IsPinned() bool {
	return false
}

func (o *FlagOption) GetName() string {
	return o.Name
}

func (o *FlagOption) GetDescription() string {
	return o.Description
}

func (o *FlagOption) GetFlags() *flag.FlagSet {
	return &o.Flags
}

func (o *FlagOption) Run(value string) error {
	// Parse our configured flags.
	if err := o.Parse(value); err != nil {
		return err
	}

	if o.AfterParse != nil {
		if err := o.AfterParse(); err != nil {
			return err
		}
	}
	return nil
}

// Option implementation that displays help for a configured ConfigFlag.
type helpOption struct {
	cf       ConfigFlag
	afterRun func() // If not 'nil', execute this function after displaying the help.
}

func (o *helpOption) IsPinned() bool {
	return true
}

func (o *helpOption) GetName() string {
	return "help"
}

func (o *helpOption) GetDescription() string {
	return `Displays this help message. Can be run as "help,<option>" to display help for an option.`
}

func (o *helpOption) GetFlags() *flag.FlagSet {
	return nil
}

func (o *helpOption) Run(value string) error {
	if o.afterRun != nil {
		defer o.afterRun()
	}

	if value == "" {
		return PrintHelp(o.cf)
	}

	outErr := getErrOutput(o.cf)

	opt := getOptionFor(o.cf, value)
	if opt != nil {
		fmt.Fprintf(outErr, "Help for '%s': %s\n", opt.GetName(), opt.GetDescription())
		flags := opt.GetFlags()
		flags.SetOutput(outErr)
		flags.PrintDefaults()
		return nil
	}

	fmt.Fprintf(outErr, "Unknown option '%s'\n", value)
	return nil
}

func parseOptionParams(value string) (option, params string) {
	// Strip off the first component; use this as the option name.
	idx := strings.IndexRune(value, ',')

	if idx == -1 {
		option, params = value, ""
	} else {
		option, params = value[:idx], value[(idx+1):]
	}
	return
}

func getOptionFor(cf ConfigFlag, name string) Option {
	for _, option := range cf.GetOptions() {
		if option.GetName() == name {
			return option
		}
	}
	return nil
}

func getOutOutput(cf ConfigFlag) (w io.Writer) {
	w = cf.GetOut()
	if w == nil {
		w = os.Stdout
	}
	return
}

func getErrOutput(cf ConfigFlag) (w io.Writer) {
	w = cf.GetErr()
	if w == nil {
		w = os.Stderr
	}
	return
}

func GetOptionNames(cf ConfigFlag) []string {
	options := cf.GetOptions()
	optionNames := make([]string, 0, len(options))
	for _, opt := range options {
		optionNames = append(optionNames, opt.GetName())
	}
	return optionNames
}

func Parse(cf ConfigFlag, value string) error {
	option, params := parseOptionParams(value)
	if len(option) == 0 {
		return fmt.Errorf("Option cannot be empty.")
	}

	o := getOptionFor(cf, option)
	if o == nil {
		return fmt.Errorf("Invalid option: %v", option)
	}

	return o.Run(params)
}

func HelpOption(cf ConfigFlag, afterRun func()) Option {
	return &helpOption{cf, afterRun}
}

func PrintHelp(cf ConfigFlag) error {
	options := cf.GetOptions()
	helpItems := make(helpItemSlice, len(options))
	for i, option := range options {
		helpItems[i] = option
	}
	sort.Sort(helpItems)

	errOut := getErrOutput(cf)
	fmt.Fprintln(errOut, cf.GetDescription())
	return writeAlignedHelpItems(errOut, helpItems)
}

func writeAlignedHelpItems(w io.Writer, items helpItemSlice) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)

	for _, item := range items {
		fmt.Fprintf(tw, "%s\t%s\n", item.GetName(), item.GetDescription())
	}

	if err := tw.Flush(); err != nil {
		return err
	}
	return nil
}
