package tlw

import (
	"bytes"
	"io"
	"log"
	"net"
	"strconv"
	"time"

	"go.chromium.org/luci/common/errors"
	"golang.org/x/crypto/ssh"

	"infra/cros/recovery/internal/keys"
)

const defaultSSHUser = "root"

var minSHHTimeout = 2 * time.Second

func runSSH(addr string, cmd string, timeoutSec int) *RunResult {
	result := &RunResult{
		Command:  cmd,
		ExitCode: -1,
	}
	if addr == "" {
		result.Stderr = errors.Reason("addr is not initialized").Err().Error()
		return result
	}
	if timeoutSec < 60 {
		timeoutSec = 60
	}
	timeout := time.Duration(timeoutSec) * time.Second
	path := net.JoinHostPort(addr, strconv.Itoa(22))
	config := &ssh.ClientConfig{
		User:            defaultSSHUser,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         timeout,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(keys.SshSigner)},
	}
	conn, err := ssh.Dial("tcp", path, config)
	if err != nil {
		result.Stderr = err.Error()
		return result
	}
	defer conn.Close()
	err = internalSSHRun(cmd, conn, result)
	if err != nil {
		result.Stderr = errors.Annotate(err, "run cmd").Err().Error()
		return result
	}
	log.Printf("SSH Command: %s; ExitCode: %d; Stdout: %s\n", result.Command, result.ExitCode, result.Stdout)
	return result
}

func internalSSHRun(cmd string, client *ssh.Client, result *RunResult) (err error) {
	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer session.Close()

	stdOut := bytes.Buffer{}
	stdErr := bytes.Buffer{}

	session.Stdout = &stdOut
	session.Stderr = &stdErr

	err = session.Run(cmd)

	result.Stdout = readResultBuffer(stdOut)
	result.Stderr = readResultBuffer(stdErr)

	if err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok {
			result.ExitCode = exitErr.ExitStatus()
		} else {
			return err
		}
	} else {
		result.ExitCode = 0
	}
	return nil
}

func readResultBuffer(b bytes.Buffer) string {
	var result string
	if b.Len() > 0 {
		for {
			line, err := b.ReadString('\n')
			result += line
			if err != nil {
				if err == io.EOF {
					break
				}
				log.Printf("Error to read buffer: %s\n", err)
			}
			// if reading finished then stop reading buffer
			if b.Len() == 0 {
				break
			}
		}
	}
	return result
}
