package e2e_smoke_test

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"infra/chromeperf/pinpoint"

	"go.chromium.org/luci/common/errors"

	. "github.com/smartystreets/goconvey/convey"
)

// userEmail is the email address of the entity running the smoke tests.
const userEmail = "e2e@smoke.test"

// testPaths collects relevant paths for running a test suite.
type testPaths struct {
	pinpointCLI      string
	grpcServer       string
	fakelegacyServer string
}

func compile(intoDir string) (testPaths, error) {
	var paths testPaths
	for _, bin := range []struct {
		name, packagePath string
		setPath           *string
	}{
		{"pinpoint_cli.exe", "infra/chromeperf/cmd/pinpoint", &paths.pinpointCLI},
		{"grpc_pinpoint.exe", "infra/chromeperf/pinpoint_server", &paths.grpcServer},
		{"fakelegacy_pinpoint.exe", "infra/chromeperf/pinpoint/fakelegacy/bin", &paths.fakelegacyServer},
	} {
		outPath := filepath.Join(intoDir, bin.name)
		*bin.setPath = outPath

		out, err := exec.Command("go", "build", "-o", outPath, bin.packagePath).CombinedOutput()
		if err != nil {
			return testPaths{}, errors.Reason("failed to build %q; output was:\n\n%s", bin.name, out).Err()
		}
	}
	return paths, nil
}

func startProcess(onExit func(error), path string, args ...string) (cancel func(), _ error) {
	cmd := exec.Command(path, args...)
	output := new(bytes.Buffer)
	cmd.Stdout = output
	cmd.Stderr = output

	name := filepath.Base(path)
	if err := cmd.Start(); err != nil {
		return nil, errors.Annotate(err, "failed to start %q", name).Err()
	}

	go func() {
		if err := cmd.Wait(); err != nil {
			err = errors.Reason("process %q exited with %v; output was:\n\n%s", name, err, output).Err()
			onExit(err)
		}
	}()
	return func() {
		cmd.Process.Signal(os.Interrupt)
	}, nil
}

func setup(t *testing.T) (testPaths, error) {
	dir, err := ioutil.TempDir("", "pinpoint_e2e_smoke_test")
	if err != nil {
		return testPaths{}, err
	}
	t.Cleanup(func() {
		os.RemoveAll(dir)
	})

	fmt.Printf("Compiling into %q...\n", dir)
	return compile(dir)
}

// start invokes the relevant servers in the background. The cleanup function
// must always be called, even if an error is also returned.
func start(t *testing.T, paths testPaths) (cleanup func(), execCLI func(args ...string) (string, error), _ error) {
	unexpectedExit := func(err error) {
		// We never expect these processes to exit uncleanly.
		t.Errorf("Test invariant failure: unexpected unclean process exit: %v", err)
	}

	const fakelegacyPort = 1123

	var cleanups []func()
	cleanup = func() {
		for _, cl := range cleanups {
			cl()
		}
	}

	for _, p := range []struct {
		path string
		args []string
	}{{
		paths.grpcServer, []string{
			"--legacy_pinpoint_service", fmt.Sprintf("http://localhost:%d", fakelegacyPort),
			"--hardcoded_user_email", userEmail,
		},
	}, {
		paths.fakelegacyServer, []string{
			"--port", fmt.Sprint(fakelegacyPort),
			"--template-dir", "../pinpoint/fakelegacy/templates",
		},
	}} {
		cancel, err := startProcess(unexpectedExit, p.path, p.args...)
		if err != nil {
			return cleanup, nil, err
		}
		cleanups = append(cleanups, cancel)
	}

	execCLI = func(args ...string) (string, error) {
		args = append(args, "--endpoint", "localhost:60800")
		out, err := exec.Command(paths.pinpointCLI, args...).CombinedOutput()
		if err != nil {
			return "", errors.Reason("`pinpoint %q` failed with status %v; output was:\n\n%s", args, err, out).Err()
		}
		return string(out), nil
	}
	return cleanup, execCLI, nil
}

func TestScheduleJobFlow(t *testing.T) {
	paths, err := setup(t)
	if err != nil {
		t.Fatal(err)
	}

	Convey("With a fresh set of servers", t, func() {
		cleanup, execCLI, err := start(t, paths)
		defer cleanup()
		So(err, ShouldBeNil)

		Convey("list-jobs is empty", func() {
			out, err := execCLI("list-jobs")
			So(err, ShouldBeNil)
			So(out, ShouldEqual, "\n")
		})

		Convey("creating a new telemetry experiment succeeds", func() {
			out, err := execCLI(
				"experiment-telemetry-start",
				"-base-commit", "abcefg",
				"-exp-cl", "1234/5",
				"-benchmark", "jetstream2",
				"-story", "JetStream2",
				"-cfg", "linux-perf",
			)
			So(err, ShouldBeNil)

			lastSlash := strings.LastIndexByte(out, '/')
			if lastSlash == -1 {
				t.Fatalf("couldn't find URL-like path in CLI output:\n\n%s", out)
			}
			jobID := strings.TrimSpace(out[lastSlash+1:])

			Convey("get-job shows the new job", func() {
				out, err = execCLI("get-job", "-name", jobID)
				So(err, ShouldBeNil)
			})
			Convey("list-jobs shows the new job", func() {
				out, err = execCLI("list-jobs")
				So(err, ShouldBeNil)
				So(out, ShouldContainSubstring, pinpoint.LegacyJobName(jobID))
			})
		})
	})
}
