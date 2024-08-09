package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/go-git/go-billy/v5/osfs"
	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	commitgraph "github.com/go-git/go-git/v5/plumbing/format/commitgraph/v2"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/common/logging/gologger"
)

func main() {
	flag.Bool("no-cache", false, "no-op")
	flag.Bool("reset", false, "no-op")
	v := flag.Bool("v", false, "verbose")
	flag.BoolVar(v, "verbose", false, "verbose")
	flag.Parse()

	ctx := gologger.StdConfig.Use(context.Background())
	if *v {
		ctx = logging.SetLevel(ctx, logging.Debug)
	}

	targets := flag.Args()
	if len(targets) == 0 {
		targets = append(targets, "HEAD")
	}

	os.Exit(impl(ctx, targets))
}

func computeGraph(ctx context.Context) int {
	cmd := exec.Command("git", "-c", "core.commitGraph=true", "commit-graph", "write", "--append", "--reachable")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		logging.Errorf(ctx, "failed to generate commit graph: %s", err)
		return 1
	}
	return 0
}

func impl(ctx context.Context, targets []string) int {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Stderr = os.Stderr
	root, err := cmd.Output()
	if err != nil {
		logging.Errorf(ctx, "failed to find git top level directory: %s", err)
		logging.Errorf(ctx, "%s", root)
		return 1
	}

	dot_path := filepath.Join(string(bytes.TrimSpace(root)), ".git")

	repo, err := git.PlainOpen(dot_path)
	if err != nil {
		logging.Errorf(ctx, "failed to open git repo %q: %s", dot_path, err)
		return 1
	}

	did_compute := false
	var graph commitgraph.Index

	graph, err = commitgraph.OpenChainOrFileIndex(osfs.New(dot_path))
	if err != nil {
		if ret := computeGraph(ctx); ret != 0 {
			return ret
		}
		did_compute = true
		graph, err = commitgraph.OpenChainOrFileIndex(osfs.New(dot_path))
		if err != nil {
			logging.Errorf(ctx, "failed to open git commit-graph: %s", err)
			return 1
		}
	}

	maybe_recompute := func() (recomputed bool, retcode int) {
		if did_compute {
			return false, 0
		}
		did_compute = true

		if ret := computeGraph(ctx); ret != 0 {
			return true, ret
		}

		graph, err = commitgraph.OpenChainOrFileIndex(osfs.New(dot_path))
		if err != nil {
			logging.Errorf(ctx, "failed to open git commit-graph: %s", err)
			return true, 1
		}
		return true, 0
	}

	retcode := 0

	for i, target := range targets {
		resolved, err := repo.ResolveRevision(plumbing.Revision(target))
		if err != nil {
			logging.Errorf(ctx, "%d: failed to resolve revision %q: %s", i, target, err)
			retcode++
			continue
		}

		idx, err := graph.GetIndexByHash(*resolved)
		if err != nil {
			recomputed, retcode := maybe_recompute()
			if retcode != 0 {
				return retcode
			}
			if recomputed {
				idx, err = graph.GetIndexByHash(*resolved)
			}
			if err != nil {
				logging.Errorf(ctx, "%d: finding %q in commit graph: %s", i, resolved, err)
				retcode++
				continue
			}
		}

		cd, err := graph.GetCommitDataByIndex(idx)
		if err != nil {
			logging.Errorf(ctx, "%d: getting commit data for %q in commit graph: %s", i, resolved, err)
			retcode++
			continue
		}

		if cd.Generation == 0 {
			logging.Errorf(ctx, "%d: commit graph is missing generation data for %q", i, resolved)
			retcode++
			continue
		}

		// The previous git_number.py used a zero-based count.
		fmt.Println(cd.Generation - 1)
	}

	return retcode
}
