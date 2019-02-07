// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// vpythonsmoktest runs vpython in parallel to find out if there is any subtle
// race condition.

package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"

	"golang.org/x/net/context"

	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
)

// testContent is a tree of python files that will call into each other,
// triggering vpython code.
var testContent = map[string]string{
	"main.py": `#!/usr/bin/env python
import subprocess
print "Hello"

nb_child = 3
procs = [
	subprocess.Popen(["vpython", "child%d/child.py" % ((nb_child%2)+1), str(i)])
	for i in xrange(nb_child*5)
]
for p in procs:
  p.wait()
`,

	// Each child script has a different vpython spec, to force vpython to fetch
	// multiple packages simultaneously.

	// child1
	"child1/child.py": `#!/usr/bin/env python
import sys
import enum
print "Child1", sys.argv[1]
`,
	"child1/.vpython": `python_version: "2.7"
wheel: <
  name: "infra/python/wheels/enum34-py2"
  version: "version:1.1.6"
>
`,

	// child2
	"child2/child.py": `#!/usr/bin/env python
import sys
import six
print "Child2", sys.argv[1]
`,
	"child2/.vpython": `python_version: "2.7"
wheel: <
  name: "infra/python/wheels/six-py2_py3"
  version: "version:1.10.0"
>
`,

	// child3
	"child3/child.py": `#!/usr/bin/env python
import sys
import futures
print "Child3", sys.argv[1]
`,
	"child3/.vpython": `python_version: "2.7"
wheel: <
  name: "infra/python/wheels/futures-py2_py3"
  version: "version:3.1.1"
>
`,
}

func makeTree(root string, content map[string]string) error {
	// It's not the most efficient but it's good enough for our needs.
	for k, v := range content {
		p := filepath.Join(root, k)
		d := filepath.Dir(p)
		if err := os.MkdirAll(d, 0700); err != nil {
			return err
		}
		if err := ioutil.WriteFile(p, []byte(v), 0700); err != nil {
			return err
		}
	}
	return nil
}

func runTest(root string) error {
	// Create a tree of python files.
	if err := makeTree(root, testContent); err != nil {
		return err
	}
	c := exec.Command("vpython", "main.py")
	c.Dir = root
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

func mainImpl(ctx context.Context, argv []string) error {
	// Create a temporary directory, then run stuff in it.
	root, err := ioutil.TempDir("", "vpythonsmoketest")
	if err != nil {
		return err
	}
	// Clear out any environment variable that would affect vpython behavior.
	os.Setenv("VPYTHON_BYPASS", "")
	os.Setenv("VPYTHON_CLEAR_PYTHONPATH", "")
	os.Setenv("VPYTHON_DEFAULT_SPEC", "")
	os.Setenv("VPYTHON_LOG_TRACE", "")
	// Use a test-local CIPD cache.
	os.Setenv("CIPD_CACHE_DIR", filepath.Join(root, ".cipd"))
	// Use a test-local virtualenv.
	os.Setenv("VPYTHON_VIRTUALENV_ROOT", filepath.Join(root, ".vpython"))
	err = runTest(root)
	// This is important, it may fail on Windows, especially if there is any
	// stray process.
	err2 := os.RemoveAll(root)
	if err != nil {
		return err
	}
	if err2 != nil {
		return fmt.Errorf("failed to cleanup! %v", err2)
	}
	return nil
}

func main() {
	// TODO(maruel): Handle Ctrl-C.
	ctx := gologger.StdConfig.Use(logging.SetLevel(context.Background(), logging.Warning))
	if err := mainImpl(ctx, os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "vpythonsmoketest: %v\n", err)
		os.Exit(1)
	}
}
