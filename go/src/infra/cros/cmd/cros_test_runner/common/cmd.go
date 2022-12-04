package common

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"os/exec"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

// RunCommand supports running any cli command
func RunCommand(ctx context.Context, cmd *exec.Cmd, cmdName string, input proto.Message, block bool) (stdout string, stderr string, err error) {
	var se, so bytes.Buffer
	cmd.Stderr = &se
	cmd.Stdout = &so
	if input != nil {
		marshalOps := prototext.MarshalOptions{Multiline: true, Indent: "  "}
		printableInput, err := marshalOps.Marshal(input)
		if err != nil {
			logging.Infof(ctx, "error while marshaling input: %s", err.Error())
			return "", "", fmt.Errorf("error while marshaling input for cmd %s: %s", cmdName, err.Error())
		}
		logging.Infof(ctx, "input for cmd %q: %s", cmdName, string(printableInput))
		cmd.Stdin = bytes.NewReader(printableInput)
	}
	defer func() {
		stdout = so.String()
		stderr = se.String()
		logOutputs(ctx, cmdName, stdout, stderr)
	}()

	logging.Infof(ctx, "Run cmd: %q", cmd)
	if block {
		err = cmd.Run()
	} else {
		err = cmd.Start()
	}

	if err != nil {
		logging.Infof(ctx, "error found with cmd: %q: %s", cmd, err)
	}
	return
}

func RunBackGroundCommand(ctx context.Context, cmd *exec.Cmd, cmdName string, input proto.Message) error {
	if input != nil {
		marshalOps := prototext.MarshalOptions{Multiline: true, Indent: "  "}
		printableInput, err := marshalOps.Marshal(input)
		if err != nil {
			logging.Infof(ctx, "error while marshaling input: %s", err.Error())
			return fmt.Errorf("error while marshaling input for cmd %s: %s", cmdName, err.Error())
		}
		logging.Infof(ctx, "input for cmd %q: %s", cmdName, string(printableInput))
		cmd.Stdin = bytes.NewReader(printableInput)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return errors.Annotate(err, "error during getting cmd %s StdoutPipe: ", cmd).Err()
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return errors.Annotate(err, "error during getting cmd %s StderrPipe: ", cmd).Err()
	}

	multi := io.MultiReader(stdout, stderr)
	// defer func() {
	// 	stdout = so.String()
	// 	stderr = se.String()
	// 	logOutputs(ctx, cmdName, stdout, stderr)
	// }()

	logging.Infof(ctx, "Run cmd: %q", cmd)
	err = cmd.Start()

	if err != nil {
		logging.Infof(ctx, "error found with cmd: %q: %s", cmd, err)
	}

	go func(p io.Reader) {
		ReadFromStreams(ctx, p)
	}(multi)

	if err := cmd.Wait(); err != nil {
		// handle error
		logging.Infof(ctx, "error found with cmd: %q: %s", cmd, err)
		return err
	}
	return err
}

func RunCommand1(ctx context.Context, cmd *exec.Cmd, cmdName string, input proto.Message, writer io.Writer) error {
	if input != nil {
		marshalOps := prototext.MarshalOptions{Multiline: true, Indent: "  "}
		printableInput, err := marshalOps.Marshal(input)
		if err != nil {
			logging.Infof(ctx, "error while marshaling input: %s", err.Error())
			return fmt.Errorf("error while marshaling input for cmd %s: %s", cmdName, err.Error())
		}
		logging.Infof(ctx, "input for cmd %q: %s", cmdName, string(printableInput))
		cmd.Stdin = bytes.NewReader(printableInput)
	}

	//mwriter := io.MultiWriter()

	cmd.Stdout = writer
	cmd.Stderr = writer

	//multi := io.MultiReader(stdout, stderr)
	// defer func() {
	// 	stdout = so.String()
	// 	stderr = se.String()
	// 	logOutputs(ctx, cmdName, stdout, stderr)
	// }()

	logging.Infof(ctx, "Run cmd: %q", cmd)
	err := cmd.Run()
	if err != nil {
		logging.Infof(ctx, "error found with cmd: %q: %s", cmd, err)
	}

	return err
}

// logOutputs logs cmd stdout and stderr
func logOutputs(ctx context.Context, cmdName string, stdout string, stderr string) {
	if stdout != "" {
		logging.Infof(ctx, "#### stdout from %q start ####\n", cmdName)
		logging.Infof(ctx, stdout)
		log.Printf("#### stdout from %q end ####\n", cmdName)
	}
	if stderr != "" {
		logging.Infof(ctx, "#### stderr from %q start ####\n", cmdName)
		logging.Infof(ctx, stderr)
		logging.Infof(ctx, "#### stderr from %q end ####\n", cmdName)
	}
}
