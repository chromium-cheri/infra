package common

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"

	"github.com/gogo/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/logging"
)

func CreateTempFile(ctx context.Context, dirPath string, fileName string, contentStr string, contentProto proto.Message) (filePath string, err error) {
	// Create dir first if not provided
	if dirPath == "" {
		dirPath, err = CreateTempDir(ctx)
		if err != nil {
			logging.Infof(ctx, fmt.Sprintf("Temp file creation failed: %q", err.Error()))
			return "", err
		}
	}

	// If pattern includes a "*", the random string replaces the last "*".
	// Create temp file
	tmpFile, err := ioutil.TempFile(dirPath, fileName)
	if err != nil {
		logging.Infof(ctx, fmt.Sprintf("Temp file %q creation failed", tmpFile.Name()))
	}
	defer tmpFile.Close()

	if contentStr != "" {
		// Write provided content to file
		if _, err := tmpFile.Write([]byte(contentStr)); err != nil {
			logging.Infof(ctx, fmt.Sprintf("Writing content to file %q failed", tmpFile.Name()))
		}
	} else if contentProto != nil {
		// Write provided proto message to file
		marshaler := jsonpb.Marshaler{}
		if err := marshaler.Marshal(tmpFile, contentProto); err != nil {
			logging.Infof(ctx, fmt.Sprintf("Writing proto to file %q failed: %s", tmpFile.Name(), err.Error()))
			return tmpFile.Name(), err
		}
	}

	return tmpFile.Name(), err
}

func CreateTempDir(ctx context.Context) (tempDir string, err error) {
	luciTempDir := os.Getenv("TEMPDIR")
	logging.Infof(ctx, fmt.Sprintf("Luci temp Dir: %s", luciTempDir))
	tempDir, err = ioutil.TempDir(luciTempDir, "tempDir")
	if err != nil {
		logging.Infof(ctx, fmt.Sprintf("Temp dir %q creation at %q failed", tempDir, luciTempDir))
	}
	return tempDir, err
}
