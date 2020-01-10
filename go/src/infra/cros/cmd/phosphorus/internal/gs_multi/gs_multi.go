package gsmulti

import (
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/gcloud/gs"
)

type DirWriter interface {
	gs.Writer

	Dir() string
	DirWrite() (int64, error)
}

var _ DirWriter = &ProdDirWriter{}

type ProdDirWriter struct {
	gs.Writer

	// The directory to be written from
	localRootDir string
	// The directory to be written to
	gsRootDir gs.Path

	// Client to use to open per-file Writers
	Client gs.Client

	// aggregate count written across files
	count int64
}

func NewDirWriter(localPath string, gsPath gs.Path, client gs.Client) (DirWriter, error) {
	if !isValidPath(localPath) {
		return nil, errors.Reason("invalid local path").Err()
	}
	var pdw ProdDirWriter
	pdw.localRootDir = localPath
	pdw.gsRootDir = gsPath
	pdw.Client = client

	return &pdw, nil
}

func (w *ProdDirWriter) DirWrite() (int64, error) {
	writeOne := func(path string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}
		var writer gs.Writer
		relPath, err := filepath.Rel(w.localRootDir, path)
		if err != nil {
			return err
		}
		writer, err = w.Client.NewWriter(w.gsRootDir.Concat(relPath))
		if err != nil {
			return err
		}
		defer func() {
			w.count += writer.Count()
		}()
		f, _ := os.Open(path)
		fi, _ := f.Stat()
		bs := make([]byte, fi.Size())
		if _, err = f.Read(bs); err != nil {
			return err
		}
		_, err = writer.Write(bs)
		return err
	}
	err := filepath.Walk(w.localRootDir, writeOne)
	return w.Count(), err
}

func (w *ProdDirWriter) Write(d []byte) (int, error) {
	defer func() {
		w.count += w.Writer.Count()
		w.Writer = nil
	}()
	ww, err := (w.Client).NewWriter(w.gsRootDir)
	if err != nil {
		return 0, err
	}
	defer func() {
		w.count += ww.Count()
	}()
	return w.Writer.Write(d)
}

func (w *ProdDirWriter) Dir() string {
	return w.localRootDir
}

func isValidPath(path string) bool {
	coercedPath := gs.Path(path)
	b, f := coercedPath.Split()
	coercedPath = gs.MakePath(b, f)
	return string(coercedPath) == path
}
