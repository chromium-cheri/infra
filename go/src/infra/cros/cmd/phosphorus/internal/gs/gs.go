package gs

import (
	"context"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/errors"
	gcgs "go.chromium.org/luci/common/gcloud/gs"
)

// Mockable interface for writing whole directories at once
type DirWriter interface {
	WriteDir() error
}

type prodDirWriter struct {
	gcgs.Writer

	// The directory to be written from
	localRootDir string
	// The directory to be written to
	gsRootDir gcgs.Path

	//hidden, mockable interface for carrying out writes
	innerWriter innerWriter
}

var _ DirWriter = &prodDirWriter{}

type innerWriter interface {
	write(localPath string, gsPath gcgs.Path, info os.FileInfo) (int, error)
}

type innerDirWriter struct {
	// Client to use to open per-file Writers
	client gcgs.Client
}

var _ innerWriter = &innerDirWriter{}

// NewDirWriter creates a DirWriter for the given paths using the given authed client
func NewDirWriter(localPath string, gsPath Path, client AuthedClient) (DirWriter, error) {
	if err := verifyPaths(localPath, string(gsPath)); err != nil {
		return nil, err
	}
	return &prodDirWriter{
		localRootDir: localPath,
		gsRootDir:    gcgs.Path(gsPath),
		innerWriter:  &innerDirWriter{client: client},
	}, nil
}

func verifyPaths(localPath string, gsPath string) error {
	problems := []string{}
	if _, err := os.Stat(localPath); err != nil {
		problems = append(problems, "invalid local path")
	} else if _, err := os.Open(localPath); err != nil {
		problems = append(problems, "unreadable local path")
	}
	if _, err := url.Parse(gsPath); err != nil {
		problems = append(problems, "invalid GS path")
	}
	if len(problems) > 0 {
		return errors.Reason("path errors: %s", strings.Join(problems, ", ")).Err()
	}
	return nil
}

// CreateDirWriter creates a DirWriter for the given paths, first producing an authed client with the given context and flags
func CreateDirWriter(ctx context.Context, localPath string, gsPath Path, authFlags *authcli.Flags) (DirWriter, error) {
	cli, err := newAuthedClient(ctx, authFlags)
	if err != nil {
		return nil, err
	}
	return NewDirWriter(localPath, gsPath, cli)
}

// Shims for client to not have to import from gcloud.gs in addition to this
type Path gcgs.Path
type AuthedClient gcgs.Client

// Write all files in the subtree of the local path to the corresponding places
//  in the subtree of the GS path
func (w *prodDirWriter) WriteDir() error {
	writeOne := func(path string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(w.localRootDir, path)
		if err != nil {
			return err
		}
		_, err = w.innerWriter.write(path, w.gsRootDir.Concat(relPath), info)
		return err
	}
	return filepath.Walk(w.localRootDir, writeOne)
}

func (w *innerDirWriter) write(src string, dest gcgs.Path, info os.FileInfo) (int, error) {
	f, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	writer, err := w.client.NewWriter(dest)
	if err != nil {
		return 0, err
	}
	bs := make([]byte, info.Size())
	if _, err = f.Read(bs); err != nil {
		return 0, err
	}
	return writer.Write(bs)
}

func newAuthenticatedTransport(ctx context.Context, f *authcli.Flags) (http.RoundTripper, error) {
	o, err := f.Options()
	if err != nil {
		return nil, errors.Annotate(err, "create authenticated transport").Err()
	}
	a := auth.NewAuthenticator(ctx, auth.SilentLogin, o)
	return a.Transport()
}

// Create a client with the given auth flags
func newAuthedClient(ctx context.Context, f *authcli.Flags) (AuthedClient, error) {
	t, err := newAuthenticatedTransport(ctx, f)
	if err != nil {
		return nil, err
	}
	return gcgs.NewProdClient(ctx, t)
}
