// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Bench is a simple benchmarking tool for Chromium builds.
package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// main is the entry point of our tool.
func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", err)
		os.Exit(1)
	}

	os.Exit(0)
}

// run contains the main logic of the benchmarking tool.
func run() error {
	// Ensure we have a $HOME environment variable set, even on platforms that don't have it by
	// default, like Windows.
	if os.Getenv("HOME") == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to get home directory: %w", err)
		}
		if err = os.Setenv("HOME", homeDir); err != nil {
			return fmt.Errorf("failed to set $HOME environment variable: %w", err)
		}
	}

	if err := parseFlags(); err != nil {
		return err
	}

	// Get the list of commits to benchmark at.
	commits, err := getCommits(*revision, *numCommits)
	if err != nil {
		return err
	}

	// Make any necessary changes to our environment variables.
	if err := setupEnvironment(); err != nil {
		return err
	}

	// Print some information about the active configuration.
	fmt.Fprintf(os.Stderr, "\nBenchmark:\n")
	fmt.Fprintf(os.Stderr, "- Number of runs: %d\n", *runs)
	fmt.Fprintf(os.Stderr, "- Starting revision: %s\n", *revision)
	fmt.Fprintf(os.Stderr, "- Number of commits per run: %d\n", len(commits))
	if len(commits) > 1 {
		fmt.Fprintf(os.Stderr, "- Skip commits made by robots: %t\n", *skipRobots)
	}
	fmt.Fprintf(os.Stderr, "- Commit to cherry-pick: %s\n", *cherryPick)
	fmt.Fprintf(os.Stderr, "- Commit to revert: %s\n", *revertCommit)
	if *targetsFromRule != "" {
		msg := fmt.Sprintf("- Targets: All targets using rule %q", *targetsFromRule)
		if *targetsFilterPrefix != "" {
			msg = fmt.Sprintf("%s with prefix %q", msg, *targetsFilterPrefix)
		}
		fmt.Fprintf(os.Stderr, "%s\n", msg)
	} else {
		fmt.Fprintf(os.Stderr, "- Targets: %s\n", strings.Join(targets, ", "))
	}
	if *clean {
		fmt.Fprintf(os.Stderr, "- Build mode: Clean builds\n")
	} else if *clobber {
		fmt.Fprintf(os.Stderr, "- Build mode: Clobber builds\n")
	} else {
		fmt.Fprintf(os.Stderr, "- Build mode: Incremental builds\n")
	}

	fmt.Fprintf(os.Stderr, "\nPaths:\n")
	fmt.Fprintf(os.Stderr, "- depot_tools: %s\n", *depotTools)
	fmt.Fprintf(os.Stderr, "- chromium/src: %s\n", *workspaceRoot)
	fmt.Fprintf(os.Stderr, "- results.csv file: %s\n", *resultsPath)
	fmt.Fprintf(os.Stderr, "- Output directory: %s\n", *outputDir)

	fmt.Fprintf(os.Stderr, "\nBuild configuration (gn args):\n")
	fmt.Fprintf(os.Stderr, "- Using Siso: %t\n", *useSiso)
	fmt.Fprintf(os.Stderr, "- Using remote execution: %t\n", *useRemoteExec)
	msg := fmt.Sprintf("- Using reclient: %t", *useReclient)
	if *useReclient && *reclientVersion != "" {
		msg = fmt.Sprintf("%s (version %s)", msg, *reclientVersion)
	}
	fmt.Fprintf(os.Stderr, "%s\n", msg)
	fmt.Fprintf(os.Stderr, "- Symbol level: %d\n", *symbolLevel)
	fmt.Fprintf(os.Stderr, "- Component build: %t\n", *componentBuild)

	fmt.Fprintf(os.Stderr, "\nAdvanced settings:\n")
	if *useRemoteExec {
		fmt.Fprintf(os.Stderr, "- Enable racing: %t\n", *racing)
		fmt.Fprintf(os.Stderr, "- Enable local fallback: %t\n", *localFallback)
	}
	fmt.Fprintf(os.Stderr, "- Enable deps cache: %t\n", *depsCache)
	fmt.Fprintf(os.Stderr, "- Use .d file parsing: %t\n", !*noFastDeps)
	fmt.Fprintf(os.Stderr, "- Keep deps cache across cleans: %t\n", *keepDepsCache)
	fmt.Fprintf(os.Stderr, "- Number of gn threads: %d\n", *gnThreads)

	// Print some interesting information about the system.
	fmt.Fprintf(os.Stderr, "\nSystem information:\n")
	fmt.Fprintf(os.Stderr, "- Number of gn threads: %d\n", *gnThreads)
	fmt.Fprintf(os.Stderr, "- CPUs: %s\n", cpuInfo())
	fmt.Fprintf(os.Stderr, "- Memory: %s\n", memInfo())

	fmt.Fprintf(os.Stderr, "\nGetting launch approvals:\n")

	// Open the results file for writing.
	if *resultsPath == "" {
		results = csv.NewWriter(io.Discard)
	} else {
		fmt.Fprintln(os.Stderr, "- Opening results log ...")
		f, err := os.OpenFile(*resultsPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return fmt.Errorf("failed to open results file: %w", err)
		}
		defer func() {
			if err := f.Close(); err != nil {
				fmt.Fprintf(os.Stderr, "failed to close results file, data might be incomplete: %v\n", err)
			}
		}()
		results = csv.NewWriter(f)
		defer func() {
			results.Flush()
			if err := results.Error(); err != nil {
				fmt.Fprintf(os.Stderr, "failed to flush results to disk, data might be incomplete: %v\n", err)
			}
		}()
	}

	// Run the benchmark.
	for i := 0; i < *runs; i++ {
		fmt.Fprintf(os.Stderr, "\nBenchmark run %d/%d:\n", i+1, *runs)
		for _, commit := range commits {
			// Ensure that the workspace is clean and has no pending changes or untracked files.
			if err := cleanWorkspace(); err != nil {
				return err
			}

			// Sync to the commit using "gclient sync".
			if err = syncToRevision(commit); err != nil {
				return err
			}

			if *clean {
				// Clean the output directory using "gn clean".
				if err = cleanOutputDir(*outputDir); err != nil {
					return err
				}
			}

			// Run "gn gen" to generate the build files.
			if err = gnGen(*outputDir); err != nil {
				return err
			}

			if *targetsFromRule != "" {
				// Run `ninja -t targets` to get the list of targets to build.
				if targets, err = getTargetsUsingRule(); err != nil {
					return err
				}

				// If specified, filter the targets to only include those with the given prefix.
				if *targetsFilterPrefix != "" {
					targets = filterTargets(targets, *targetsFilterPrefix)
				}
			}

			// Write the list of targets to build into the Ninja file. This avoids
			// running into the "command line too long" error when building many targets.
			if err = setDefaultTargets(*outputDir, targets); err != nil {
				return err
			}

			// Build the target using "autoninja".
			if err = autoNinja(); err != nil {
				return err
			}
		}
	}

	return nil
}

// getTargetsUsingRule runs "ninja -t targets" to get the list of targets that use the given rule.
func getTargetsUsingRule() ([]string, error) {
	cmd := exec.Command("ninja", "-C", *outputDir, "-t", "targets", "rule", *targetsFromRule)
	if *useSiso {
		cmd = exec.Command("siso", "query", "targets", "-C", *outputDir, "-rule", *targetsFromRule)
	}
	cmd.Dir = *workspaceRoot
	start := time.Now()
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get targets using rule %q: %w", *targetsFromRule, err)
	}
	if err := results.Write([]string{"ninja_targets", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
		return nil, fmt.Errorf("failed to write results: %w", err)
	}
	var targets []string
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		targets = append(targets, scanner.Text())
	}
	fmt.Fprintf(os.Stderr, "- Found %d targets using rule %q.\n", len(targets), *targetsFromRule)
	return targets, nil
}

// filterTargets filters the list of targets to only include those with the given prefix.
func filterTargets(targets []string, prefix string) []string {
	var filtered []string
	for _, target := range targets {
		if strings.HasPrefix(target, prefix) {
			filtered = append(filtered, target)
		}
	}
	fmt.Fprintf(os.Stderr, "- Filtered target list down to %d targets using prefix %q.\n", len(filtered), prefix)
	return filtered
}

// setDefaultTargets reads the existing Ninja file and replaces the `default` target with the
// list of targets we want to build. This is a trick how we can pass a long list of targets to
// `autoninja` without running into the "command line too long" error.
func setDefaultTargets(outputDir string, targets []string) (err error) {
	fmt.Fprintln(os.Stderr, "- Writing default targets to Ninja file ...")

	ninjaFile := filepath.Join(outputDir, "build.ninja")
	f, err := os.OpenFile(ninjaFile, os.O_RDWR, 0644)
	if err != nil {
		return fmt.Errorf("failed to open Ninja file %q: %w", ninjaFile, err)
	}
	defer func() {
		if f != nil {
			if e := f.Close(); e != nil && err == nil {
				err = fmt.Errorf("failed to close %q: %w", ninjaFile, e)
			}
		}
	}()

	newNinjaFile := filepath.Join(outputDir, "build.ninja.new")
	nf, err := os.Create(newNinjaFile)
	if err != nil {
		return fmt.Errorf("failed to create new Ninja file %q: %w", newNinjaFile, err)
	}
	defer func() {
		if nf != nil {
			if e := nf.Close(); e != nil && err == nil {
				err = fmt.Errorf("failed to close %q: %w", newNinjaFile, e)
			}
		}
	}()

	// Read the build.ninja file line by line. When we find the "default" line, we replace it
	// with the list of targets we want to build.
	scanner := bufio.NewScanner(f)
	writer := bufio.NewWriter(nf)
	defer func() {
		if writer != nil {
			if e := writer.Flush(); e != nil && err == nil {
				err = fmt.Errorf("failed to flush %q: %w", newNinjaFile, e)
			}
		}
	}()
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "default ") {
			if _, err = writer.WriteString("default $\n"); err != nil {
				return fmt.Errorf("failed to write to %q: %w", newNinjaFile, err)
			}
			for i := 0; i < len(targets); i++ {
				lineEnd := " $\n"
				if i == len(targets)-1 {
					lineEnd = "\n"
				}
				if _, err = fmt.Fprintf(writer, "    %s%s", targets[i], lineEnd); err != nil {
					return fmt.Errorf("failed to write to %q: %w", newNinjaFile, err)
				}
			}
			continue
		}
		if _, err = fmt.Fprintln(writer, line); err != nil {
			return fmt.Errorf("failed to write to %q: %w", newNinjaFile, err)
		}
	}

	// Replace the old Ninja file with the new one.
	if err = writer.Flush(); err != nil {
		return fmt.Errorf("failed to flush %q: %w", newNinjaFile, err)
	}
	writer = nil
	if err = nf.Close(); err != nil {
		return fmt.Errorf("failed to close %q: %w", newNinjaFile, err)
	}
	nf = nil
	if err = f.Close(); err != nil {
		return fmt.Errorf("failed to close %q: %w", ninjaFile, err)
	}
	f = nil
	if err = os.Rename(newNinjaFile, ninjaFile); err != nil {
		return fmt.Errorf("failed to rename %q to %q: %w", ninjaFile, newNinjaFile, err)
	}

	return nil
}

// setupEnvironment sets up the necessary environment variables for the benchmark.
func setupEnvironment() error {
	// Unset any environment variables that might interfere with the benchmark.
	// We will set them ourselves if necessary. Ignore errors, as these variables might not be set.
	_ = os.Unsetenv("NINJA_STATUS")
	_ = os.Unsetenv("NINJA_SUMMARIZE_BUILD")
	_ = os.Unsetenv("RBE_exec_strategy")
	_ = os.Unsetenv("SISO_LIMITS")

	// Set UPDATE_DEPOT_TOOLS=0 in our environment to avoid updating depot_tools during the
	// benchmark. We take care to update it once before the benchmark starts.
	if err := os.Setenv("UPDATE_DEPOT_TOOLS", "0"); err != nil {
		return fmt.Errorf("failed to set $UPDATE_DEPOT_TOOLS: %w", err)
	}

	var sisoExperiments, sisoLimits []string

	// Set environment variables for the benchmark, if necessary.
	if *useReclient {
		if *depsCache {
			if err := os.Setenv("RBE_enable_deps_cache", "true"); err != nil {
				return fmt.Errorf("failed to set $RBE_enable_deps_cache: %w", err)
			}
		} else {
			if err := os.Setenv("RBE_enable_deps_cache", "false"); err != nil {
				return fmt.Errorf("failed to set $RBE_enable_deps_cache: %w", err)
			}
		}

		if *racing {
			if err := os.Setenv("RBE_exec_strategy", "racing"); err != nil {
				return fmt.Errorf("failed to set $RBE_exec_strategy: %w", err)
			}
		} else if *localFallback {
			if err := os.Setenv("RBE_exec_strategy", "remote_local_fallback"); err != nil {
				return fmt.Errorf("failed to set $RBE_exec_strategy: %w", err)
			}
		} else {
			if err := os.Setenv("RBE_exec_strategy", "remote"); err != nil {
				return fmt.Errorf("failed to set $RBE_exec_strategy: %w", err)
			}
		}
	}

	if *useSiso {
		if *noFastDeps {
			sisoExperiments = append(sisoExperiments, "no-fast-deps")
		}

		if *racing && runtime.GOOS == "darwin" {
			// Warn the user that Siso does not use fastlocal by default on a Mac.
			fmt.Fprintln(os.Stderr,
				"Warning: Racing mode is enabled, but Siso's native RBE client",
				"might not use it by default on a Mac.")
			fmt.Fprintln(os.Stderr,
				"If you want, you can manually override this by setting",
				"$SISO_LIMITS to 'fastlocal=N',")
			fmt.Fprintln(os.Stderr,
				"where N is the maximum number of local jobs you want to run",
				"in parallel.")
		} else if !*racing {
			sisoLimits = append(sisoLimits, "fastlocal=0")
		}

		if !*localFallback {
			sisoExperiments = append(sisoExperiments, "no-local-fallback")
		}
	}

	if err := os.Setenv("SISO_EXPERIMENTS", strings.Join(sisoExperiments, ",")); err != nil {
		return err
	}
	if err := os.Setenv("SISO_LIMITS", strings.Join(sisoLimits, ",")); err != nil {
		return err
	}

	return nil
}

// cleanWorkspace removes all untracked files and resets the workspace to a clean state.
func cleanWorkspace() error {
	fmt.Fprintln(os.Stderr, "- Cleaning workspace ...")

	// Check if the workspace is clean.
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = *workspaceRoot
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to check if workspace is clean: %w", err)
	}

	// If the workspace is clean, we can exit early.
	if len(out) == 0 {
		return nil
	}

	// Find and delete all untracked files in the workspace. There must be some way to do this
	// with `git clean`, but I can't figure it out, it always leaves some files behind.
	// Untracked files are marked as lines beginning with "??".
	scanner := bufio.NewScanner(bytes.NewReader(out))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "??") {
			file := strings.TrimSpace(strings.TrimPrefix(line, "??"))
			if err := os.Remove(filepath.Join(*workspaceRoot, file)); err != nil {
				// If the file did not exist, we probably deleted its parent directory
				// already, so we can ignore the error.
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				return fmt.Errorf("failed to delete untracked file %q: %w", file, err)
			}
			fmt.Fprintf(os.Stderr, "- Deleted untracked file %q ...\n", file)
		}
	}

	// Now run "git reset --hard" to clean any modified files.
	fmt.Fprintln(os.Stderr, "- Resetting all modified files in the workspace ...")
	cmd = exec.Command("git", "reset", "--hard")
	cmd.Dir = *workspaceRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	start := time.Now()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to reset workspace: %w", err)
	}
	if err := results.Write([]string{"git_reset", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
		return fmt.Errorf("failed to write results: %w", err)
	}

	return nil
}

// cleanOutputDir runs "gn clean" to clean the output directory.
func cleanOutputDir(outputDir string) error {
	fmt.Fprintln(os.Stderr, "- Cleaning the output directory ...")

	// Delete reproxy's cache, if requested.
	if *useReclient && !*keepDepsCache {
		err := os.RemoveAll(filepath.Join(*workspaceRoot, "..", ".reproxy_cache"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("failed to delete reproxy cache: %w", err)
		}
	}

	// Recursively delete the output directory.
	if err := os.RemoveAll(outputDir); err != nil {
		return fmt.Errorf("failed to delete output directory: %w", err)
	}

	return nil
}

// syncToRevision runs "gclient sync" to sync to a specific commit, if necessary.
func syncToRevision(commit string) error {
	// Switch to the commit using "git switch".
	fmt.Fprintf(os.Stderr, "- Switching to commit %s ...\n", commit)
	cmd := exec.Command("git", "switch", "--detach", "--discard-changes", commit)
	cmd.Dir = *workspaceRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	start := time.Now()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to `git switch` to commit %q: %w", commit, err)
	}
	if err := results.Write([]string{"git_switch", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
		return fmt.Errorf("failed to write results: %w", err)
	}

	// Patch the DEPS file to inject the reclient version if necessary.
	if *useReclient && *reclientVersion != "" {
		if err := injectReclientVersion(*workspaceRoot, *reclientVersion); err != nil {
			return err
		}
	}

	// Apply any cherry-pick or revert operations.
	if *cherryPick != "" {
		fmt.Fprintf(os.Stderr, "- Cherry-picking %s ...\n", *cherryPick)
		cmd := exec.Command("git", "cherry-pick", "--no-commit", *cherryPick)
		cmd.Dir = *workspaceRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		start := time.Now()
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to cherry-pick %q: %w", *cherryPick, err)
		}
		if err := results.Write([]string{"git_cherry_pick", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
			return fmt.Errorf("failed to write results: %w", err)
		}
	}

	if *revertCommit != "" {
		fmt.Fprintf(os.Stderr, "- Reverting commit %s ...\n", *revertCommit)
		cmd := exec.Command("git", "revert", "--no-commit", *revertCommit)
		cmd.Dir = *workspaceRoot
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		start := time.Now()
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to revert commit %q: %w", *revertCommit, err)
		}
		if err := results.Write([]string{"git_revert", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
			return fmt.Errorf("failed to write results: %w", err)
		}
	}

	// Sync dependencies and run hooks using `gclient sync` if necessary.
	fmt.Fprintln(os.Stderr, "- Running `gclient sync` ...")
	cmd = exec.Command(filepath.Join(*depotTools, "gclient"), "sync", "--delete_unversioned_trees")
	cmd.Dir = *workspaceRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	start = time.Now()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to checkout commit %q: %w", commit, err)
	}
	if err := results.Write([]string{"gclient_sync", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
		return fmt.Errorf("failed to write results: %w", err)
	}

	return nil
}

// injectReclientVersion patches the DEPS file to inject the reclient version.
func injectReclientVersion(workspaceRoot, reclientVersion string) error {
	fmt.Fprintf(os.Stderr, "- Patching DEPS file with reclient version %s ...\n", reclientVersion)

	depsFile := filepath.Join(workspaceRoot, "DEPS")
	contents, err := os.ReadFile(depsFile)
	if err != nil {
		return fmt.Errorf("failed to read DEPS file: %w", err)
	}

	// Find the line that contains the reclient version.
	scanner := bufio.NewScanner(bytes.NewReader(contents))
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(strings.TrimSpace(line), "'reclient_version':") {
			line = fmt.Sprintf("  'reclient_version': 're_client_version:%s',", reclientVersion)
		}
		lines = append(lines, line)
	}

	// Write the patched contents back to the DEPS file.
	if _, err := writeIfChanged(depsFile, []byte(strings.Join(lines, "\n"))); err != nil {
		return fmt.Errorf("failed to write DEPS file: %w", err)
	}

	return nil
}

// gnGen runs "gn gen" to generate the build files.
func gnGen(outputDir string) error {
	fmt.Fprintln(os.Stderr, "- Generating Ninja files ...")

	// Ensure that the output directory exists.
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write the GN args to outputDir/args.gn if they have changed.
	gnArgs := []string{
		"use_siso = " + strconv.FormatBool(*useSiso),
		"use_remoteexec = " + strconv.FormatBool(*useRemoteExec),
		"use_reclient = " + strconv.FormatBool(*useReclient),
		"symbol_level = " + strconv.Itoa(*symbolLevel),
		"is_component_build = " + strconv.FormatBool(*componentBuild),
	}
	argsFile := filepath.Join(outputDir, "args.gn")
	argsContents := []byte(strings.Join(gnArgs, "\n"))
	if _, err := writeIfChanged(argsFile, argsContents); err != nil {
		return fmt.Errorf("failed to write GN args to %q: %w", argsFile, err)
	}

	cmd := exec.Command("gn", "gen", outputDir, "--threads="+strconv.Itoa(*gnThreads))
	cmd.Dir = *workspaceRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	start := time.Now()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to generate Ninja files: %w", err)
	}
	if err := results.Write([]string{"gn_gen", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
		return fmt.Errorf("failed to write results: %w", err)
	}
	return nil
}

// autoNinja runs "autoninja" to build the target.
func autoNinja() error {
	fmt.Fprintln(os.Stderr, "- Building targets ...")

	autoninjaArgs := []string{
		"-C", *outputDir,
	}
	if *clobber {
		autoninjaArgs = append(autoninjaArgs, "-clobber")
	}
	autoninjaEnv := os.Environ()
	if !*useSiso {
		autoninjaEnv = append(autoninjaEnv, "NINJA_STATUS=[%r processes, %f/%t @ %o/s : %es ] ")
	}

	cmd := exec.Command(filepath.Join(*depotTools, "autoninja"), autoninjaArgs...)
	cmd.Dir = *workspaceRoot
	cmd.Env = autoninjaEnv
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	start := time.Now()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build failed: %w", err)
	}
	if err := results.Write([]string{"build", fmt.Sprintf("%f", time.Since(start).Seconds())}); err != nil {
		return fmt.Errorf("failed to write results: %w", err)
	}

	return nil
}

// writeIfChanged writes the given content to the file, but only if the content has changed.
// It returns true if the file was written, false if it was not written, and an error if the
// operation failed.
func writeIfChanged(filename string, content []byte) (written bool, err error) {
	// Read the current content, if any.
	current, err := os.ReadFile(filename)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("failed to read file %q: %w", filename, err)
	}

	// Check if the content has changed.
	if bytes.Equal(current, content) {
		return false, nil
	}

	// Write the new content.
	if err = os.WriteFile(filename, content, 0644); err != nil {
		return true, fmt.Errorf("failed to write file %q: %w", filename, err)
	}
	return true, nil
}
