package gs

import (
	"context"
	"io"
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
	// The directory to be written from
	localRootDir string
	// The directory to be written to
	gsRootDir gcgs.Path

	//mockable means of carrying out file-level writes
	client AuthedClient
}

var _ DirWriter = &prodDirWriter{}

// Mockable wrapper around the core "spin up subWriter" flow
type AuthedClient interface {
	NewWriter(p Path) (io.Writer, error)
}

type realAuthedClient struct {
	client gcgs.Client
}

var _ AuthedClient = &realAuthedClient{}

func (c *realAuthedClient) NewWriter(p Path) (io.Writer, error) {
	return c.client.NewWriter(gcgs.Path(p))
}

// NewDirWriter creates an object which can write a directory and its subdirectories to the given Google Storage path
func NewDirWriter(localPath string, gsPath Path, client AuthedClient) (DirWriter, error) {
	if err := verifyPaths(localPath, string(gsPath)); err != nil {
		return nil, err
	}
	return &prodDirWriter{
		localRootDir: localPath,
		gsRootDir:    gcgs.Path(gsPath),
		client:       client,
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
	cli, err := NewAuthedClient(ctx, authFlags)
	if err != nil {
		return nil, err
	}
	return NewDirWriter(localPath, gsPath, cli)
}

// Shim for users of this lib to not have to import from gcloud.gs in addition to this
type Path gcgs.Path

// Write all files in the subtree of the local path to the corresponding places
//  in the subtree of the GS path
func (w *prodDirWriter) WriteDir() error {
	writeOne := func(srcPath string, info os.FileInfo, err error) error {
		if info.IsDir() {
			return nil
		}
		if err != nil {
			return err
		}
		relPath, err := filepath.Rel(w.localRootDir, srcPath)
		if err != nil {
			return err
		}
		dest := Path(w.gsRootDir.Concat(relPath))
		f, err := os.Open(srcPath)
		if err != nil {
			return err
		}
		writer, err := w.client.NewWriter(dest)
		if err != nil {
			return err
		}
		bs := make([]byte, info.Size())
		if _, err = f.Read(bs); err != nil {
			return err
		}
		_, err = writer.Write(bs)
		return err
	}
	return filepath.Walk(w.localRootDir, writeOne)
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
func NewAuthedClient(ctx context.Context, f *authcli.Flags) (AuthedClient, error) {
	t, err := newAuthenticatedTransport(ctx, f)
	if err != nil {
		return nil, err
	}
	cli, err := gcgs.NewProdClient(ctx, t)
	if err != nil {
		return nil, err
	}
	return &realAuthedClient{client: cli}, nil
}
