// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/context"

	"github.com/luci/luci-go/common/errors"
	"github.com/luci/luci-go/common/retry"
	"github.com/luci/luci-go/common/system/environ"
	"github.com/luci/luci-go/common/testing/testfs"

	. "github.com/smartystreets/goconvey/convey"
)

const testAgentFailedReturnCode = 128

type testAgentRequest struct {
	// ReturnCode is the return code that the agent should return with on success.
	ReturnCode int

	// ReadStdin, if true, instructs the Agent to read from STDIN and reflect it
	// in its response.
	ReadStdin bool

	// Stdout is the content that will be printed to STDOUT.
	Stdout []byte

	// Stderr is the content that will be printed to STDERR.
	Stderr []byte

	// BlockIndefinitely, if true, instructs the process to block indefinitely.
	BlockIndefinitely bool
}

type testAgentResponse struct {
	// Args is the set of arguments received by the test agent.
	Args []string

	// Env is the initial sorted environment received by the agent.
	Env []string

	// Incomplete indicates that the Agent's execution was incomplete.
	//
	// When the Agent starts, it will write a response with Incomplete set to
	// true. After it intentionally exits, it will write a second response with
	// Incomplete set to false.
	Incomplete bool

	// Stdin is the contents of STDIN, if ReadStdin was true.
	Stdin []byte
}

func TestGitCommand(t *testing.T) {
	// Special testing bootstrap case.
	const runTestAgentENV = "INFRA_TOOLS_GIT_TEST_TESTING_AGENT"
	if tb := os.Getenv(runTestAgentENV); tb != "" {
		if err := os.Unsetenv(runTestAgentENV); err != nil {
			log.Printf("Failed to clear %q: %s", runTestAgentENV, err)
			os.Exit(testAgentFailedReturnCode)
		}

		// Invoke our main agent entry point.
		//
		// Note that we cut off the executable and injected "-test.run" arguments.
		os.Exit(testGitCommandAgent(tb, tb+".out", os.Args[3:]))
		return
	}

	// Begin: actual test code.
	t.Parallel()

	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("failed to get self executable: %s", err)
	}

	Convey(`Using a test setup for "Git" command`, t, testfs.MustWithTempDir(t, "git_command", func(tdir string) {
		var in testAgentRequest
		var out testAgentResponse
		gc := GitCommand{
			Git:                executable,
			RetrySentinelValue: "foo",
			testParseSkipArgs:  2, // Skip arguments added in "runAgent".
		}
		var env environ.Env

		inPath := filepath.Join(tdir, "agent_params.json")
		writeRequest := func() {
			d, err := json.Marshal(&in)
			if err != nil {
				t.Fatalf("Failed to marshal params %#v: %s", in, err)
			}

			if err := ioutil.WriteFile(inPath, d, 0644); err != nil {
				t.Fatalf("Failed to write agent JSON params: %s", err)
			}
		}

		prepareAgentEnv := func(vars ...string) []string {
			sort.Strings(vars)
			return vars
		}

		outPath := inPath + ".out"
		var args []string
		runAgent := func(c context.Context) (int, error) {
			writeRequest()

			// Clone inputs so we can modify them for the test harness.
			env := env.Clone()
			args := append([]string{"-test.run", "^TestGitCommand$"}, args...)
			env.Set(runTestAgentENV, inPath)

			rc, err := gc.Run(c, args, env)
			if err == nil && rc == testAgentFailedReturnCode {
				t.Fatalf("Test agent failed: %d", rc)
			}

			// Read in the resulting params.
			switch _, err := os.Stat(outPath); {
			case err == nil:
				resp, err := ioutil.ReadFile(outPath)
				if err != nil {
					t.Fatalf("Failed to read agent JSON response: %s", err)
				}
				if err := json.Unmarshal(resp, &out); err != nil {
					t.Fatalf("Failed to unmarshal agent params: %s", err)
				}

			case os.IsNotExist(err):
				t.Logf("WARNING: No agent output file produced.")

			default:
				t.Fatalf("Failed to stat agent output file: %s", err)
			}

			return rc, err
		}

		c := context.Background()

		Convey(`Testing GitCommandDirect`, func() {
			args = []string{"status"}

			Convey(`Can perform a basic execution`, func() {
				var stdin = []byte("o hai there!")

				in.ReturnCode = 123
				in.ReadStdin = true

				env.Set("FOO", "BAR")
				gc.LowSpeedLimit = 1000
				gc.LowSpeedTime = 10 * time.Second
				gc.Stdin = bytes.NewReader(stdin)

				rc, err := runAgent(c)
				So(err, ShouldBeNil)
				So(rc, ShouldEqual, in.ReturnCode)

				So(out, ShouldResemble, testAgentResponse{
					Args: []string{"status"},
					Env: prepareAgentEnv(
						"FOO=BAR",
						"GIT_HTTP_LOW_SPEED_LIMIT=1000",
						"GIT_HTTP_LOW_SPEED_TIME=10",
						sentinelGitWrapperNestLevel+"=1",
					),
					Stdin: stdin,
				})
			})

			Convey(`If the nest level is exceeded, will fail immediately.`, func() {
				env.Set(sentinelGitWrapperNestLevel, strconv.Itoa(gitWrapperMaxNesting+1))

				rc, err := runAgent(c)
				So(err, ShouldBeNil)
				So(rc, ShouldEqual, gitWrapperErrorReturnCode)
			})
		})

		Convey(`Testing GitCommandRetry.`, func() {
			args = []string{"clone", "<repo>"}

			Convey(`Can perform a basic execution`, func() {
				var stdin = []byte("o hai there!")
				var stdout, stderr bytes.Buffer

				in.ReturnCode = 123
				in.ReadStdin = true
				in.Stdout = []byte("foo\nbar\nbaz")
				in.Stderr = []byte("qux\npants\nshirt")

				env.Set("FOO", "BAR")
				gc.LowSpeedLimit = 1000
				gc.LowSpeedTime = 10 * time.Second
				gc.Stdin = bytes.NewReader(stdin)
				gc.Stdout = &stdout
				gc.Stderr = &stderr

				rc, err := runAgent(c)
				So(err, ShouldBeNil)
				So(rc, ShouldEqual, in.ReturnCode)

				So(out, ShouldResemble, testAgentResponse{
					Args: []string{"clone", "<repo>"},
					Env: []string{
						"FOO=BAR",
						"GIT_HTTP_LOW_SPEED_LIMIT=1000",
						"GIT_HTTP_LOW_SPEED_TIME=10",
						sentinelGitWrapperEnv + "=foo",
						"INFRA_GIT_WRAPPER_NEST_LEVEL=1",
					},
					Stdin: stdin,
				})
				So(stdout.Bytes(), ShouldResemble, in.Stdout)
				So(stderr.Bytes(), ShouldResemble, in.Stderr)
			})

			Convey(`Will fail if Git target does not exist`, func() {
				gc.Git = filepath.Join(tdir, "nonexist")

				_, err := runAgent(c)
				So(err, ShouldNotBeNil)
			})

			Convey(`When configured with a retry regexp`, func() {
				const numRetries = 10
				counter := 0
				var onNext func()
				gc.RetryList = []*regexp.Regexp{
					regexp.MustCompile("foo.*bar.*baz"),
				}
				gc.Retry = func() retry.Iterator { return &countingRetryIterator{&counter, numRetries, &onNext} }

				for _, tc := range []struct {
					name      string
					installTo *[]byte
				}{
					{"stdout", &in.Stdout},
					{"stderr", &in.Stderr},
				} {
					Convey(fmt.Sprintf(`When configured to emit that regexp to %s.`, tc.name), func() {
						*tc.installTo = []byte(strings.Join([]string{
							"nothing to see here",
							"splitting: foo bar",
							"baz end split",
							"one line foo bar baz end line",
							"tail",
						}, "\n"))

						Convey(`Will not retry if the process returns zero.`, func() {
							rc, err := runAgent(c)
							So(err, ShouldBeNil)
							So(rc, ShouldEqual, in.ReturnCode)
							So(counter, ShouldEqual, 0)
						})

						Convey(`Will not retry if already retrying.`, func() {
							env.Set(sentinelGitWrapperEnv, "")
							in.ReturnCode = 42

							rc, err := runAgent(c)
							So(err, ShouldBeNil)
							So(rc, ShouldEqual, in.ReturnCode)
							So(counter, ShouldEqual, 0)
						})

						Convey(`Will retry if the process returns non-zero.`, func() {
							in.ReturnCode = 42

							rc, err := runAgent(c)
							So(err, ShouldBeNil)
							So(rc, ShouldEqual, in.ReturnCode)
							So(counter, ShouldEqual, numRetries+1)
						})

						Convey(`Will stop retrying if a subsequent attempt returns zero.`, func() {
							in.ReturnCode = 42
							onNext = func() {
								if counter == numRetries-1 {
									// The next time we run, we will return 0.
									in.ReturnCode = 0
									writeRequest()
								}
							}

							rc, err := runAgent(c)
							So(err, ShouldBeNil)
							So(rc, ShouldEqual, 0)
							So(counter, ShouldEqual, numRetries-1)
						})

						Convey(`Will stop retrying if a subsequent does not include a retry string.`, func() {
							in.ReturnCode = 42
							onNext = func() {
								if counter == numRetries-1 {
									// The next time we run, we will not output a transient error
									// string.
									*tc.installTo = []byte("does not match the regex")
									writeRequest()
								}
							}

							rc, err := runAgent(c)
							So(err, ShouldBeNil)
							So(rc, ShouldEqual, in.ReturnCode)
							So(counter, ShouldEqual, numRetries-1)
						})
					})

					Convey(fmt.Sprintf(`Will not retry if that regexp is not encountered (%s).`, tc.name), func() {
						in.ReturnCode = 42
						*tc.installTo = []byte(strings.Join([]string{
							"nothing to see here",
							"splitting: foo bar",
							"baz end split",
							"tail",
						}, "\n"))

						rc, err := runAgent(c)
						So(err, ShouldBeNil)
						So(rc, ShouldEqual, in.ReturnCode)
						So(counter, ShouldEqual, 0)
					})
				}

				Convey(`Will retry if the regexp is encountered on both STDOUT and STDERR.`, func() {
					in.ReturnCode = 42
					in.Stdout = []byte("ohai there foo, how are bar and baz?")
					in.Stderr = []byte("there once was a dog named foo, who passed the bar a bazillion times.")

					rc, err := runAgent(c)
					So(err, ShouldBeNil)
					So(rc, ShouldEqual, in.ReturnCode)
					So(counter, ShouldEqual, 11)
				})
			})

			Convey(`Can be terminated by cancelling the Context.`, func() {
				c, cancelFunc := context.WithCancel(c)
				defer cancelFunc()

				// The process will block indefinitely. After it has successfully started,
				// cancel out Context to terminate it.
				in.BlockIndefinitely = true

				// Poll for our incomplete output file, then cancel.
				gc.testOnStart = func() {
					for {
						t.Logf("Polling for output file [%s]...", outPath)
						switch _, err := os.Stat(outPath); {
						case err == nil:
							cancelFunc()
							return

						case os.IsNotExist(err):
							time.Sleep(10 * time.Millisecond)

						default:
							t.Fatalf("Failed to poll for output file [%q]: %s", outPath, err)
						}
					}
				}

				rc, err := runAgent(c)
				So(err, ShouldBeNil)
				So(rc, ShouldNotEqual, 0)
				So(out.Incomplete, ShouldBeTrue)
			})
		})

		Convey(`Testing GitCommandAugmentVersion`, func() {
			args = []string{"version"}

			var stdout bytes.Buffer
			gc.Stdout = &stdout

			Convey(`If the Agent emits a single line, will augment it with our version.`, func() {
				in.Stdout = []byte("foo\n")

				rc, err := runAgent(c)
				So(err, ShouldBeNil)
				So(rc, ShouldEqual, 0)
				So(out.Args, ShouldResemble, args)

				v := stdout.String()
				So(v, ShouldStartWith, "foo")
				So(v, ShouldContainSubstring, "- wrapped by CIPD")
				So(v, ShouldEndWith, "\n")
			})

			Convey(`If the Agent emits no newline, will not augment anything.`, func() {
				in.Stdout = []byte("foo")

				rc, err := runAgent(c)
				So(err, ShouldBeNil)
				So(rc, ShouldEqual, 0)
				So(stdout.Bytes(), ShouldResemble, in.Stdout)
			})
		})
	}))
}

// testGitCommandAgent is the TestGitCommand testing agent entry point.
func testGitCommandAgent(reqPath, resPath string, args []string) (rc int) {
	// Always emit our output params.
	out := testAgentResponse{
		Args:       args,
		Env:        environ.System().Sorted(),
		Incomplete: true,
	}

	writeResponse := func() (err error) {
		fd, err := os.Create(resPath)
		if err != nil {
			return errors.Annotate(err).Reason("failed to create output file").Err()
		}
		defer func() {
			if closeErr := fd.Close(); err == nil && closeErr != nil {
				err = errors.Annotate(closeErr).Reason("failed to close output file").Err()
			}
		}()

		if err := json.NewEncoder(fd).Encode(&out); err != nil {
			return errors.Annotate(err).Reason("failed to encode response JSON").Err()
		}
		return nil
	}

	// Write our initial (Incomplete) response.
	if err := writeResponse(); err != nil {
		log.Printf("Failed to write initial response: %s", err)
		return testAgentFailedReturnCode
	}

	// Write our final response on completion.
	defer func() {
		out.Incomplete = false
		if err := writeResponse(); err != nil {
			log.Printf("Failed to write final response: %s", err)
			rc = testAgentFailedReturnCode
		}
	}()

	// Read in our request.
	var in testAgentRequest
	d, err := ioutil.ReadFile(reqPath)
	if err != nil {
		log.Printf("Failed to read input params: %s", err)
		return testAgentFailedReturnCode
	}

	if err := json.Unmarshal(d, &in); err != nil {
		log.Printf("Failed to unmarshal input params: %s", err)
		return testAgentFailedReturnCode
	}

	// Read STDIN.
	if in.ReadStdin {
		if out.Stdin, err = ioutil.ReadAll(os.Stdin); err != nil {
			log.Printf("Failed to read STDIN: %s", err)
			return testAgentFailedReturnCode
		}
	}

	// Write STDOUT / STDERR.
	if _, err := os.Stdout.Write(in.Stdout); err != nil {
		log.Printf("Failed to write STDOUT: %s", err)
		return testAgentFailedReturnCode
	}
	if _, err := os.Stderr.Write(in.Stderr); err != nil {
		log.Printf("Failed to write STDERR: %s", err)
		return testAgentFailedReturnCode
	}

	if in.BlockIndefinitely {
		for {
			time.Sleep(time.Second)
		}
	}

	return in.ReturnCode
}

type countingRetryIterator struct {
	counter *int
	retries int

	onNext *func()
}

func (it *countingRetryIterator) Next(context.Context, error) time.Duration {
	*it.counter++
	if it.retries == 0 {
		return retry.Stop
	}
	it.retries--

	if fn := *it.onNext; fn != nil {
		fn()
	}

	return 0
}

func shouldHaveENV(actual interface{}, expected ...interface{}) string {
	a, ok := actual.([]string)
	if !ok {
		return "actual must be a []string"
	}

	if len(expected) != 2 {
		return "expected must contain one NAME and one VALUE"
	}
	expName, ok := expected[0].(string)
	if !ok {
		return "first expected value must be a NAME string"
	}
	expValue, ok := expected[1].(string)
	if !ok {
		return "second expected value must be a VALUE string"
	}

	env := environ.New(a)
	if v, ok := env.Get(expName); ok && v == expValue {
		return ""
	}
	return fmt.Sprintf("Environment does not contain %s=%s", expName, expValue)
}
