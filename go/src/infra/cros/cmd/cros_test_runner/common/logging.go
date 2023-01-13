package common

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/gogo/protobuf/jsonpb"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/luciexe/build"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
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

// LogExecutionDetails logs provided cmds to build step.
func LogExecutionDetails(ctx context.Context, step *build.Step, cmds []string) {
	outputLog := step.Log("Execution Details")
	logCmdsStr := fmt.Sprintf("%+q", cmds)
	_, err := outputLog.Write([]byte(logCmdsStr))
	if err != nil {
		logging.Infof(ctx, "Failed to create execution details for cmd: %q", cmds)
	}
}

// WriteProtoToStepLog writes provided proto to build step.
func WriteProtoToStepLog(ctx context.Context, step *build.Step, proto proto.Message, logText string) {
	outputLog := step.Log(logText)
	marshaller := protojson.MarshalOptions{Multiline: true, Indent: "  "}
	bytes, err := marshaller.Marshal(proto)
	if err != nil {
		logging.Infof(ctx, "%s: %q", fmt.Sprintf("Marshalling %q failed:", logText), err.Error())
	}
	_, err = outputLog.Write(bytes)
	if err != nil {
		logging.Infof(ctx, "%s: %q", fmt.Sprintf("Writing %q failed:", logText), err.Error())
	}
}

// ReadFromStreams reads from provided streams and writes to provided writer.
func ReadFromStream(ctx context.Context, stream io.Reader, writer io.Writer) {
	const maxCapacity = 4096 * 1024
	scanner := bufio.NewScanner(stream)
	// Expand the buffer size to avoid deadlocks on heavy logs
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		writer.Write([]byte(scanner.Text() + "\n"))
	}
	if scanner.Err() != nil {
		logging.Infof(ctx, "Failed to read pipe: ", scanner.Err())
	}
	logging.Infof(ctx, "stream reading done")
}

// WriteProtoToJsonFile writes provided proto to a json file.
func WriteProtoToJsonFile(ctx context.Context, dirPath string, fileName string, inputProto proto.Message) (string, error) {
	protoFilePath := path.Join(dirPath, fileName)
	f, err := os.Create(protoFilePath)
	if err != nil {
		return "", fmt.Errorf("error during creating file %q: %s", fileName, err.Error())
	}
	defer f.Close()

	bytes, err := protojson.Marshal(inputProto)
	if err != nil {
		return "", fmt.Errorf("error during marshalling proto for %q: %s", fileName, err.Error())
	}

	_, err = f.Write(bytes)
	if err != nil {
		return "", fmt.Errorf("error during writing proto to file %q: %s", fileName, err.Error())
	}

	logging.Infof(ctx, "proto successfully written to file: %s", bytes)

	err = f.Close()
	if err != nil {
		return "", fmt.Errorf("error during closing file %q: %s", fileName, err.Error())
	}

	return protoFilePath, nil
}
