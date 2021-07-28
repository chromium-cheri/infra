package io

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"infra/cros/recovery/internal/log"
	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
)

const remoteTar = "/bin/tar"
const localTar = "/usr/bin/tar"
const defaultSSHPort = 22

// CopyFileFrom copies a single file from remote device to local
// machine. req contains the complete path of the source file on the
// remote machine, and the complete path of the destination directory
// on the local machine where the source file will be copied. The
// destination path is just the directory name, and does not include
// the filename.
func CopyFileFrom(ctx context.Context, pool *sshpool.Pool,
	req *tlw.CopyRequest) error {
	resource := req.Resource
	remoteSrc := req.PathSource
	localDest := req.PathDestination

	if pool == nil {
		return errors.New("CopyFileFrom: ssh pool is not initialized")
	} else if remoteSrc == "" {
		return errors.New("CopyFileFrom: source path is empty")
	} else if localDest == "" {
		return errors.New("CopyFileFrom: destination path is empty")
	}

	addr := net.JoinHostPort(resource, strconv.Itoa(defaultSSHPort))
	client, err := pool.Get(addr)

	if err != nil {
		return fmt.Errorf("CopyFileFrom: %q: failed to get "+
			"client from pool:%s", addr, err)
	}
	defer pool.Put(addr, client)

	session, err := client.NewSession()
	if err != nil {
		return errors.New("CopyFileFrom: failed to create SSH session")
	}

	defer session.Close()

	fileName := filepath.Base(remoteSrc)
	localDest = filepath.Join(localDest, fileName)

	log.Debug(ctx, "remoteSrc :%s:", remoteSrc)
	log.Debug(ctx, "after appending fileName, localDest :%s:", localDest)

	rCmd := fmt.Sprintf("%s -c --gzip -C %s %s", remoteTar,
		filepath.Dir(remoteSrc), fileName)

	p, err := session.StdoutPipe()
	if err != nil {
		return errors.New(fmt.Sprintf("Error with obtaining the stdout pipe :%v", err))
	}

	if err := session.Start(rCmd); err != nil {
		return errors.New(fmt.Sprintf("Error with starting the rCmd %s: %v", rCmd, err))
	}

	defer session.Wait()

	tmpDir, err2 := ioutil.TempDir(filepath.Dir(localDest),
		filepath.Base(localDest)+".")
	if err2 != nil {
		return errors.New(fmt.Sprintf("error with creating "+
			"temporary dir %s :%v", tmpDir, err2))
	}

	defer os.RemoveAll(tmpDir)

	lCmd := exec.CommandContext(ctx, localTar, "-x", "--gzip",
		"-C", tmpDir)
	lCmd.Stdin = p

	if err := lCmd.Run(); err != nil {
		return fmt.Errorf("Error with running the local command: %v", err)
	}

	var tmpLocalFile = filepath.Join(tmpDir, fileName)
	log.Debug(ctx, "tmpLocalFile :%s:", tmpLocalFile)

	if err := os.Rename(tmpLocalFile, localDest); err != nil {
		return fmt.Errorf("moving local file :%s: to :%s: failed %v",
			tmpLocalFile, localDest, err)
	}

	log.Debug(ctx, "Moved :%s: to :%s:", tmpLocalFile, localDest)

	return nil
}
