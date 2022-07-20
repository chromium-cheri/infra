package common

import (
	"context"
	"fmt"
	"strings"

	"github.com/gogo/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
)

var (
	marshaller = jsonpb.Marshaler{
		Indent:       "  ", // set indent to avoid arbitrary indent (go/go-proto-stability#storing-generated-output)
		OrigName:     true,
		EmitDefaults: true,
	}

	unmarshaller = jsonpb.Unmarshaler{
		AllowUnknownFields: true,
	}
)

func LogProto(ctx context.Context, step *build.Step, outputProto proto.Message, logName string) error {
	var err error
	if step != nil {
		outputLog := step.Log(logName)
		if err = marshaller.Marshal(outputLog, outputProto); err != nil {
			logging.Infof(ctx, "%s: %q", fmt.Sprintf("Marshalling %q failed:", logName), err.Error())
		}
	}
	return err
}

// PrintToLog prints cmd, stdout, stderr to log
func PrintToLog(ctx context.Context, cmd string, stdout string, stderr string) {
	if cmd != "" {
		logging.Infof(ctx, "%q command execution", cmd)
	}
	if stdout != "" {
		logging.Infof(ctx, "stdout: %s", stdout)
	}
	if stderr != "" {
		logging.Infof(ctx, "stderr: %s", stderr)
	}
}

func LogExecutionDetails(ctx context.Context, step *build.Step, cmd string) {
	outputLog := step.Log("Execution Details")
	logCmdStr := strings.ReplaceAll(cmd, " ", ",\n")
	_, err := outputLog.Write([]byte(logCmdStr))
	if err != nil {
		logging.Infof(ctx, "Failed to create execution details for cmd: %q", cmd)
	}
}
