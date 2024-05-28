package main

import (
	"archive/tar"
	"compress/gzip"
	"context"
	_ "embed"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/archive"
	"go.chromium.org/luci/common/errors"
)

type SourceCode struct {
	RelativePath string
	SourcePath   string
}

type ImageInformation struct {
	Dockerfile     string
	Sources        []*SourceCode
	BinaryOut      string
	GoMainFilePath string
	GoBasePath     string
	Tag            string
}

const defaultArtifactRegistry = "us-docker.pkg.dev/cros-registry/test-services/"

var dockerClient *client.Client

//go:embed Dockerfiles/ctpv2/Dockerfile
var ctpv2Dockerfile []byte

func writeDockerfiles(directory string) {
	os.WriteFile(path.Join(directory, "Dockerfile_ctpv2"), ctpv2Dockerfile, 0644)
}

func main() {
	var err error
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	dockerClient, err = client.NewClientWithOpts(
		client.WithVersion("1.41"),
	)
	if err != nil {
		log.Printf("failed to setup docker client, %s", err)
		return
	}

	dir, err := os.MkdirTemp("", "sourcecode")
	if err != nil {
		log.Println(errors.Annotate(err, "failed to create temp directory").Err())
		return
	}
	defer os.RemoveAll(dir)

	Ctpv2ImageInformation := &ImageInformation{
		Dockerfile:     "Dockerfile_ctpv2",
		GoBasePath:     "infra",
		GoMainFilePath: path.Join("cros", "cmd", "ctpv2", "main.go"),
		BinaryOut:      "../ctpv2",
		Tag:            "example:testing",
		Sources: []*SourceCode{
			{RelativePath: "", SourcePath: "https://chromium.googlesource.com/infra/infra/+archive/refs/heads/main/go/src.tar.gz"},
			{RelativePath: path.Join("go.chromium.org", "luci"), SourcePath: "https://chromium.googlesource.com/infra/luci/luci-go/+archive/refs/heads/main.tar.gz"},
			{RelativePath: path.Join("go.chromium.org", "chromiumos", "config"), SourcePath: "https://chromium.googlesource.com/chromiumos/config/+archive/refs/heads/main.tar.gz"},
			{RelativePath: path.Join("go.chromium.org", "chromiumos", "infra", "proto"), SourcePath: "https://chromium.googlesource.com/chromiumos/infra/proto/+archive/refs/heads/main.tar.gz"},
		},
	}

	if err = buildImageWithInformation(dir, Ctpv2ImageInformation); err != nil {
		log.Println(err)
		return
	}
}

func buildImageWithInformation(dir string, imageInfo *ImageInformation) error {
	err := downloadSources(dir, imageInfo.Sources)
	if err != nil {
		return err
	}

	if err = os.WriteFile(path.Join(dir, imageInfo.Dockerfile), ctpv2Dockerfile, 0644); err != nil {
		return errors.Annotate(err, "failed to write %s", imageInfo.Dockerfile).Err()
	}

	if err := buildGoBinary(path.Join(dir, imageInfo.GoBasePath), imageInfo.BinaryOut, imageInfo.GoMainFilePath); err != nil {
		log.Printf("failed to build ctpv2, %s", err)
		return errors.Annotate(err, "failed to build ctpv2").Err()
	}

	if err = buildImage(dir, imageInfo.Dockerfile, imageInfo.Tag); err != nil {
		return errors.Annotate(err, "failed to build image").Err()
	}

	return nil
}

func buildImage(directory, dockerfile, tag string) error {
	buildCtx, _ := archive.TarWithOptions(directory, &archive.TarOptions{})

	buildOptions := types.ImageBuildOptions{
		Dockerfile: dockerfile,
		Tags:       []string{defaultArtifactRegistry + tag},
	}

	ctx := context.Background()
	imageBuildResponse, err := dockerClient.ImageBuild(ctx, buildCtx, buildOptions)
	if err != nil {
		return errors.Annotate(err, "docker client failed on ImageBuild").Err()
	}
	defer imageBuildResponse.Body.Close()

	_, err = io.Copy(os.Stdout, imageBuildResponse.Body)
	if err != nil {
		return errors.Annotate(err, "failed to output docker image build").Err()
	}

	/*
		Might need to refactor to using docker through CLI.
		Having trouble providing Auth through the types.ImagePushOptions
		and it will likely be easy to gcloud auth using the same setup that exists
		in trv2, and the same setup for ensuring docker in other services. For now though,
		this at least builds the image locally.
	*/

	// log.Printf("Pushing %s", defaultArtifactRegistry+tag)
	// imagePushResponse, err := dockerClient.ImagePush(ctx, defaultArtifactRegistry+tag, types.ImagePushOptions{
	// 	RegistryAuth: "123",
	// })
	// if err != nil {
	// 	return errors.Annotate(err, "docker client failed to ImagePush").Err()
	// }
	// defer imagePushResponse.Close()

	// _, err = io.Copy(os.Stdout, imagePushResponse)
	// if err != nil {
	// 	return errors.Annotate(err, "failed to output docker image push").Err()
	// }

	return nil
}

func buildGoBinary(buildDirectory, binaryPath, mainPath string) error {
	os.Setenv("CGO_ENABLED", "0")
	gobuild := exec.Command("go", "build", "-o", binaryPath, mainPath)
	gobuild.Dir = buildDirectory
	out, err := gobuild.CombinedOutput()
	if err != nil {
		log.Println(string(out))
		return err
	}

	return nil
}

func downloadSources(baseDirectory string, sources []*SourceCode) error {
	for _, source := range sources {
		err := downloadSourceCode(
			path.Join(baseDirectory, source.RelativePath),
			source.SourcePath,
		)
		if err != nil {
			return errors.Annotate(err, "failed to download %s", source.SourcePath).Err()
		}
	}

	return nil
}

// Download file to temp directory
func downloadSourceCode(directory, url string) error {
	log.Printf("Downloading %s", url)
	resp, err := http.Get(url)
	if err != nil {
		return errors.Annotate(err, "failed to get file from url: %s", url).Err()
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("bad status from url: %s %s", url, resp.Status)
	}

	gz, err := gzip.NewReader(resp.Body)
	if err != nil {
		return errors.Annotate(err, "failed to create gzip reader").Err()
	}

	err = untarAll(gz, directory)

	return nil
}

func untarAll(r io.Reader, outdir string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		switch {
		case err == io.EOF:
			// Scanned all files.
			return nil
		case err != nil:
			return errors.Annotate(err, "untarMatching").Err()
		default:
			if err := extractOne(tr, h, outdir); err != nil {
				return errors.Annotate(err, "untarMatching").Err()
			}
		}
	}
}

func extractOne(r io.Reader, h *tar.Header, outdir string) error {
	t := filepath.Join(outdir, h.Name)
	if h.FileInfo().IsDir() {
		return createDir(t)
	}
	return writeFile(r, t, h.Size)
}

func createDir(path string) error {
	return os.MkdirAll(path, 0750)
}

// writeFile writes one file of given size from a Read()er to path.
func writeFile(r io.Reader, path string, size int64) error {
	if err := createContainingDir(path); err != nil {
		return errors.Annotate(err, "writeFile").Err()
	}
	f, err := os.Create(path)
	if err != nil {
		return errors.Annotate(err, "writeFile").Err()
	}

	n, err := io.CopyN(f, r, size)
	if err != nil {
		return errors.Annotate(err, "writeFile to %s", path).Err()
	}
	if n != size {
		return errors.Reason("writeFile to %s: wrote %d bytes, want %d", path, n, size).Err()
	}
	return nil
}

func createContainingDir(path string) error {
	return createDir(filepath.Dir(path))
}
