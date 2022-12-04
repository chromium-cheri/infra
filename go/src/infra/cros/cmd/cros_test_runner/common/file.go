package common

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/gogo/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	build_api "go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
)

func CreateTempFile(ctx context.Context, dirPath string, fileName string, contentStr string, contentProto proto.Message) (filePath string, err error) {
	// Create dir first if not provided
	if dirPath == "" {
		dirPath, err = CreateTempDir(ctx, "tempDir")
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

func CreateTempDir(ctx context.Context, tempDirPattern string) (tempDir string, err error) {
	luciTempDir := os.Getenv("TEMPDIR")
	logging.Infof(ctx, fmt.Sprintf("Luci temp Dir: %s", luciTempDir))
	tempDir, err = os.MkdirTemp(luciTempDir, tempDirPattern)
	if err != nil {
		logging.Infof(ctx, fmt.Sprintf("Temp dir %q creation at %q failed", tempDir, luciTempDir))
	}
	return tempDir, err
}

func CreateImagePath(ctx context.Context, i *build_api.ContainerImageInfo) (string, error) {
	if i.GetName() == "" {
		return "", errors.Reason("create image path: name is empty").Err()
	}
	if i.GetRepository() == nil {
		return "", errors.Reason("create image path: no repository info").Err()
	}
	r := i.GetRepository()
	if r.GetHostname() == "" || r.GetProject() == "" {
		return "", errors.Reason("create image path: repository info is missing").Err()
	}
	if len(i.GetTags()) == 0 {
		return "", errors.Reason("create image path: no tags found").Err()
	}
	// TODO: update logic ow to choose tags.
	tag := i.GetTags()[0]
	path := fmt.Sprintf("%s/%s/%s:%s", r.GetHostname(), r.GetProject(), i.GetName(), tag)
	logging.Infof(ctx, "container image: %q", path)
	return path, nil
}

// createRegistryName creates the Registry name used for authing to docker.
func CreateRegistryName(i *build_api.ContainerImageInfo) (string, error) {
	if i.GetRepository() == nil {
		return "", errors.Reason("create image path: no repository info").Err()
	}
	r := i.GetRepository()
	if r.GetHostname() == "" || r.GetProject() == "" {
		return "", errors.Reason("create image path: repository info is missing").Err()
	}
	return fmt.Sprintf("%s/%s", r.GetHostname(), r.GetProject()), nil
}

// AddContentsToLog adds contents of the file of fileName to log
func AddFileContentsToLog(ctx context.Context, fileName string, rootDir string, msgToAdd string, writer io.Writer) error {
	filePath, err := FindFile(ctx, fileName, rootDir)
	if err != nil {
		logging.Infof(ctx, "%s finding file '%s' at '%s' failed:%s", msgToAdd, fileName, rootDir, err)
		return err
	}
	fileContents, err := ioutil.ReadFile(filePath)
	if err != nil {
		logging.Infof(ctx, "%s reading file '%s' at '%s' failed:%s", msgToAdd, fileName, filePath, err)
		return err
	}

	_, err = writer.Write(fileContents)
	if err != nil {
		logging.Infof(ctx, "%s writing contains '%s' at '%s' failed:%s", msgToAdd, fileName, rootDir, err)
	}
	logging.Infof(ctx, "%s file '%s' info at '%s':\n\n%s\n", msgToAdd, fileName, filePath, string(fileContents))
	return nil
}

// FindFile finds file path in rootDir of fileName
func FindFile(ctx context.Context, fileName string, rootDir string) (string, error) {
	filePath := ""
	filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == fileName {
			filePath = path
		}
		return nil
	})

	if filePath != "" {
		return filePath, nil
	}

	return "", errors.Reason(fmt.Sprintf("file '%s' not found!", fileName)).Err()
}
