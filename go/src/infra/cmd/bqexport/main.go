// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// bqexport loads a BigQuery struct definition from Go source and exports a
// table definition protobuf suitable for "bqschemaupdater" to instantiate and
// process.
//
// This generator can be used to enable a BigQuery Go struct to be the canonical
// definition of a BigQuery table.
//
// Example usage:
//
//	go:generate bqexportschema -name MySchemaStruct
//
// "bqexport" supports an additional struct tag:
//
//	type MySchema struct {
//		Field string `bigquery:"field" bqexport:"opt,d=my description"`
//	}
//
// The "opt" tag instructs "bqexport" to mark that field optional. Ideally this
// would be supported directly by the BigQuery package, see:
//
// The "d=" tag instructs "bqexport" to read the remainder of the tag as a
// field description.
//
// https://github.com/GoogleCloudPlatform/google-cloud-go/issues/726
package main

import (
	"flag"
	"fmt"
	"go/build"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"unicode"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging/gologger"

	"golang.org/x/net/context"
)

var (
	pkg      = flag.String("package", "", "Name of the package to import from. If empty, use current working directory.")
	name     = flag.String("name", "", "Name of the struct within 'package' to export.")
	tableDef = flag.String("table-def-name", "", "Name of the table definition within 'package'. If empty, use <name>Table.")
	out      = flag.String("out", "",
		"Path to the output JSON File. If not supplied, the JSON will be generated in the current working directory.")

	loaderTmpl = template.Must(template.New("").Parse(`
package main

import "infra/cmd/bqexport/util"
import pkg "{{.SourcePackage}}"

func main() {
	exp := util.Exporter{
		TableDef: &pkg.{{.TableDefName}},
		Schema: &pkg.{{.StructName}}{},
	}
	exp.Main()
}`))
)

func withTempDir(fn func(string) error) error {
	tdir, err := ioutil.TempDir("", "bqexport")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tdir)
	return fn(tdir)
}

func mainImpl(c context.Context) error {
	srcDir := ""

	flag.Parse()

	if *name == "" {
		return errors.New("you must supply a name (-name)")
	}

	if *pkg == "" {
		var err error
		if srcDir, err = os.Getwd(); err != nil {
			return errors.Annotate(err, "could not get working directory").Err()
		}
		*pkg = "."
	}

	if *tableDef == "" {
		*tableDef = *name + "Table"
	}

	if *out == "" {
		*out = fmt.Sprintf("bq_%s.json", strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) && r <= unicode.MaxASCII {
				return unicode.ToLower(r)
			}
			return -1
		}, *tableDef))
	} else {
		*out = filepath.FromSlash(*out)
	}

	p, err := build.Import(*pkg, srcDir, build.FindOnly)
	if err != nil {
		return errors.Annotate(err, "could not import package at %q", *pkg).Err()
	}

	return withTempDir(func(tdir string) error {
		return generateAndRunExtractor(c, tdir, *out, p.ImportPath, *name, *tableDef)
	})
}

func generateAndRunExtractor(c context.Context, tdir, out, importPath, name, tableDef string) error {
	// Emit our "main.go".
	mainPath := filepath.Join(tdir, "main.go")
	fd, err := os.Create(mainPath)
	if err != nil {
		return errors.Annotate(err, "could not create main.go at %q", mainPath).Err()
	}
	err = loaderTmpl.Execute(fd, struct {
		SourcePackage string
		StructName    string
		TableDefName  string
	}{importPath, name, tableDef})
	if err != nil {
		fd.Close()
		return errors.Annotate(err, "could not generate main.go").Err()
	}
	if err := fd.Close(); err != nil {
		return errors.Annotate(err, "could not Close main.go").Err()
	}

	// Open our output file.
	outFd, err := os.Create(out)
	if err != nil {
		return errors.Annotate(err, "could not create output file: %s", out).Err()
	}

	// Run it.
	cmd := exec.CommandContext(c, "go", "run", mainPath)
	cmd.Stdout = outFd
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		outFd.Close()
		return errors.Annotate(err, "could not run command").Err()
	}

	if err := outFd.Close(); err != nil {
		return errors.Annotate(err, "could not close output file").Err()
	}
	return nil
}

func main() {
	c := context.Background()
	c = gologger.StdConfig.Use(c)

	if err := mainImpl(c); err != nil {
		errors.Log(c, err)
		os.Exit(1)
	}
}
