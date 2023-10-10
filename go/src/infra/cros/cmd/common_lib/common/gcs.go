// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"time"

	"cloud.google.com/go/storage"

	"go.chromium.org/chromiumos/config/go/build/api"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

var ErrBucketNotExist = errors.New("bucket does not exist")
var ErrObjectNotExist = errors.New("object does not exist")

// actionTimeout is the timeout that pertains to reading or writing
// a single file from/to GCS.
const actionTimeout = 60 * time.Second

// Storage metadata for remote file
type GSObject struct {
	Bucket string
	Object string
}

// cleanObjectPath removes the first slash in a path if any. The built-in path
// framework concerns itself with removing trailing only, and as such we do so
// bespoke.
func cleanObjectPath(objectPath string) string {
	if strings.HasPrefix(objectPath, "/") {
		return objectPath[1:]
	}
	return objectPath
}

func ParseGSURL(gsUrl string) (GSObject, error) {
	if !strings.HasPrefix(gsUrl, "gs://") {
		return GSObject{}, fmt.Errorf("gs url must begin with 'gs://', instead have, %s", gsUrl)
	}

	u, err := url.Parse(gsUrl)
	if err != nil {
		return GSObject{}, fmt.Errorf("unable to parse url, %w", err)
	}

	// Host corresponds to bucket
	// Path corresponds to object (though we need to remove prepending '/')
	return GSObject{
		Bucket: u.Host,
		Object: cleanObjectPath(u.Path),
	}, nil
}

func GetUrlPath(gsUrl string) (string, error) {
	if !strings.HasPrefix(gsUrl, "gs://") {
		return "", fmt.Errorf("gs url must begin with 'gs://', instead have, %s", gsUrl)
	}

	return gsUrl[len("gs://"):], nil

}

// DownloadFile downloads a file from a designated gsURL to a given
// path on the local file system. If the bucket does not exist,
// returns ErrBucketNotExist. If the object does not exist,
// returns ErrObjectNotExist.
func DownloadFile(ctx context.Context, client *storage.Client, gsUrl, destLocalPath string) error {
	logging.Infof(ctx, "Starting download of %s to %s", gsUrl, destLocalPath)
	object, err := ParseGSURL(gsUrl)
	if err != nil {
		return fmt.Errorf("unable to parse gs url, %w", err)
	}
	logging.Infof(ctx, "Parsed URL: %s", object)
	err = Read(ctx, client, object, destLocalPath)
	if err == ErrBucketNotExist {
		return ErrBucketNotExist
	}
	if err == ErrObjectNotExist {
		return ErrObjectNotExist
	}
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}
	return nil
}

func NewStorageClientWithDefaultAccount(ctx context.Context) (*storage.Client, error) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		return nil, err
	}
	return client, nil
}

// Read downloads a file from GCS to the given local path. If the bucket does
// not exist in GCS, the method returns ErrBucketNotExist. If the object does
// not exist in GCS, the method returns ErrObjectNotExist.
func Read(ctx context.Context, client *storage.Client, gsObject GSObject, destFilePath string) (retErr error) {
	ctx, cancel := context.WithTimeout(ctx, actionTimeout)
	defer cancel()

	reader, err := client.Bucket(gsObject.Bucket).Object(gsObject.Object).NewReader(ctx)
	if err == storage.ErrBucketNotExist {
		return ErrBucketNotExist
	}
	if err == storage.ErrObjectNotExist {
		return ErrObjectNotExist
	}
	if err != nil {
		return fmt.Errorf("opening reader: %w", err)
	}
	defer func() {
		if err := reader.Close(); err != nil && retErr == nil {
			retErr = err
		}
	}()

	dst, err := os.OpenFile(destFilePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("opening destination file %q: %w", destFilePath, err)
	}
	defer func() {
		if err := dst.Close(); err != nil && retErr == nil {
			retErr = err
		}
	}()

	if _, err := io.Copy(dst, reader); err != nil {
		return fmt.Errorf("copying to local file: %w", err)
	}
	return nil
}

// FetchImageData fetches container image metadata from provided gcs path
func FetchImageData(ctx context.Context, board string, gcsPath string) (map[string]*api.ContainerImageInfo, error) {
	if !strings.HasSuffix(gcsPath, ContainerMetadataPath) {
		gcsPath = gcsPath + ContainerMetadataPath
		logging.Infof(ctx, "container metadata path created: %s", gcsPath)
	}

	// gsutil := exec.CommandContext(ctx, "gsutil", "ls", "-l", gcsPath)
	// sort := exec.CommandContext(ctx, "sort", "-k", "2")

	// gPipe, err := gsutil.StdoutPipe()
	// if err != nil {
	// 	return nil, err
	// }

	// sort.Stdin = gPipe

	// logging.Infof(ctx, "before gsutil.start")
	// if err := gsutil.Start(); err != nil {
	// 	return nil, err
	// }
	// logging.Infof(ctx, "after gsutil.start")
	// // imageDataRaw, err := sort.Output()
	// // if err != nil {
	// // 	return nil, err
	// // }

	// logging.Infof(ctx, "sort.Output")

	// regContainerEx := regexp.MustCompile(`gs://.*.jsonpb`)
	// containerImages := regContainerEx.FindAllStringSubmatch(string(imageDataRaw), -1)

	// logging.Infof(ctx, "1....")

	// if len(containerImages) == 0 {
	// 	logging.Infof(ctx, "2....")
	// 	return nil, fmt.Errorf("Could not find any container images with given build %s", gcsPath)
	// }
	// logging.Infof(ctx, "3....")
	// archivePath := containerImages[len(containerImages)-1][0]

	cat := exec.CommandContext(ctx, "gsutil", "cat", gcsPath)
	logging.Infof(ctx, "4....")

	catOut, err := cat.Output()
	if err != nil {
		return nil, err
	}

	logging.Infof(ctx, "5....")
	metadata := &api.ContainerMetadata{}
	err = protojson.Unmarshal(catOut, metadata)
	if err != nil {
		return nil, fmt.Errorf("unable to unmarshal metadata: %s", err)
	}

	images := metadata.Containers[board].Images

	Containers := make(map[string]*api.ContainerImageInfo)
	for _, image := range images {
		Containers[image.Name] = &api.ContainerImageInfo{
			Digest:     image.Digest,
			Repository: image.Repository,
			Name:       image.Name,
			Tags:       image.Tags,
		}
	}

	logging.Infof(ctx, "6....")
	return Containers, nil
}

func FetchImageData2(ctx context.Context, gcsPath string) (*api.ContainerMetadata, error) {
	if !strings.HasSuffix(gcsPath, ContainerMetadataPath) {
		gcsPath = gcsPath + ContainerMetadataPath
	}

	gsutil := exec.CommandContext(ctx, "gsutil", "ls", "-l", gcsPath)
	sort := exec.CommandContext(ctx, "sort", "-k", "2")

	gPipe, err := gsutil.StdoutPipe()
	if err != nil {
		return nil, err
	}

	sort.Stdin = gPipe

	if err := gsutil.Start(); err != nil {
		return nil, err
	}
	imageDataRaw, err := sort.Output()
	if err != nil {
		return nil, err
	}

	regContainerEx := regexp.MustCompile(`gs://.*.jsonpb`)
	containerImages := regContainerEx.FindAllStringSubmatch(string(imageDataRaw), -1)

	if len(containerImages) == 0 {
		return nil, fmt.Errorf("Could not find any container images with given build %s", gcsPath)
	}
	archivePath := containerImages[len(containerImages)-1][0]

	cat := exec.CommandContext(ctx, "gsutil", "cat", archivePath)

	catOut, err := cat.Output()
	if err != nil {
		return nil, err
	}

	metadata := &api.ContainerMetadata{}
	err = protojson.Unmarshal(catOut, metadata)
	if err != nil {
		return nil, fmt.Errorf("unable to unmarshal metadata: %s", err)
	}

	return metadata, nil
}

// ReadProtoJsonFile reads a protocol buffer from the given file.
func ReadProtoJsonFile(ctx context.Context, filePath string, outputProto proto.Message) (retErr error) {
	_, fileName := path.Split(filePath)

	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("opening file %q: %w", fileName, err)
	}
	defer func() {
		err := f.Close()
		if err != nil && retErr == nil {
			retErr = fmt.Errorf("error closing file %q: %w", fileName, err)
		}
	}()

	bytes, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("reading file %q: %w", fileName, err)
	}

	log.Printf("proto successfully read from file: %s", string(bytes))

	opts := protojson.UnmarshalOptions{DiscardUnknown: true}
	err = opts.Unmarshal(bytes, outputProto)
	if err != nil {
		return fmt.Errorf("unmarshalling proto for %q: %w", fileName, err)
	}

	return nil
}
