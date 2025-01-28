package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"sync"

	"go.chromium.org/luci/cipd/client/cipd/pkg"
	"go.chromium.org/luci/cipd/client/cipd/reader"
	"go.chromium.org/luci/common/sync/parallel"
)

func must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

type Descriptor struct {
	MediaType    string            `json:"mediaType,omitempty"`
	Digest       string            `json:"digest,omitempty"`
	Size         int64             `json:"size,omitempty"`
	Urls         []string          `json:"urls,omitempty"`
	Annotations  map[string]string `json:"annotations,omitempty"`
	Data         string            `json:"data,omitempty"`
	ArtifactType string            `json:"artifactType,omitempty"`
}

type Schema struct {
	Version      int          `json:"schemaVersion,omitempty"`
	MediaType    string       `json:"mediaType,omitempty"`
	ArtifactType string       `json:"artifactType,omitempty"`
	Config       Descriptor   `json:"config,omitempty"`
	Layers       []Descriptor `json:"layers,omitempty"`
}

// Transforms an existing CIPD package on disk into a theoretical OCI Image
// Manifest 1.1 JSON.
//
// Manifest spec: https://github.com/opencontainers/image-spec/blob/main/manifest.md
//
// Some things (like mediaType fields) are made up for this theoretical format.
func main() {
	path := ""
	opts := reader.OpenInstanceOpts{
		VerificationMode: reader.SkipHashVerification,
		// Just some random InstanceID - it doesn't matter for this tool.
		InstanceID: "Ie7jj9gt87p4M9aSPqoogrnGqkR8aNKYTR5m3gUOc3oC",
	}
	switch {
	case len(os.Args) == 2:
		path = os.Args[1]
	default:
		fmt.Fprintln(os.Stderr, "cipd_oci_manifest path/to/pkg")
		os.Exit(1)
	}

	ctx := context.Background()
	input := must(reader.OpenInstance(ctx, must(pkg.NewFileSource(path)), opts))
	defer input.Close(ctx, false)

	output := &Schema{
		Version: 2,
		// I think this mediaType may be incorrect, because we're going to have
		// out-of-spec layer descriptors?
		MediaType:    "application/vnd.oci.image.manifest.v1+json",
		ArtifactType: "application/vnd.google.archive.v1+json",
		// Config?
		Layers: []Descriptor{},
	}

	P := runtime.NumCPU() * 2

	out := make(chan Descriptor, P*2)
	files := input.Files()
	fcount := len(files)

	wg := sync.WaitGroup{}
	wg.Add(fcount)
	go parallel.WorkPool(P, func(c chan<- func() error) {
		for _, file := range files {
			c <- func() error {
				defer wg.Done()

				desc := Descriptor{
					Annotations: map[string]string{
						"path": file.Name(),
					},
				}

				// TODO: model these attributes in a better way
				if file.Executable() {
					desc.Annotations["exec"] = "1"
				}
				if file.Writable() {
					desc.Annotations["writeable"] = "1"
				}
				if mt := file.ModTime(); !mt.IsZero() {
					desc.Annotations["modtime"] = mt.String()
				}
				if wa := file.WinAttrs(); wa != 0 {
					desc.Annotations["win_attrs"] = wa.String()
				}

				h := sha256.New()
				var data []byte
				if file.Symlink() {
					desc.MediaType = "application/vnd.google.archive.symlink.v1"
					data = []byte(must(file.SymlinkTarget()))
					desc.Data = base64.RawStdEncoding.EncodeToString(data)
				} else {
					desc.MediaType = "application/octet-stream"
					rc := must(file.Open())
					defer rc.Close()
					data = must(io.ReadAll(rc))
				}
				desc.Size = int64(len(data))
				desc.Digest = "sha256:" + hex.EncodeToString(h.Sum(nil))

				out <- desc
				return nil
			}
		}
	})

	go func() {
		wg.Wait()
		close(out)
	}()

	counter := 0
	for desc := range out {
		counter++
		if counter%1000 == 0 {
			fmt.Fprintf(os.Stderr, "added %d/%d files\r", counter, fcount)
		}

		i, _ := slices.BinarySearchFunc(output.Layers, desc, func(el, target Descriptor) int {
			return cmp.Compare(el.Annotations["path"], target.Annotations["path"])
		})
		output.Layers = slices.Insert(output.Layers, i, desc)
	}
	fmt.Fprintf(os.Stderr, "added %d/%d files\r", counter, fcount)
	fmt.Fprintln(os.Stderr, "\nserializing")

	// TODO: Deterministically serialize manifest
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(output); err != nil {
		panic(err)
	}
}
