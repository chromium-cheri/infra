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
	"infra/libs/sshpool"
)

const defaultSSHUser = "root"

type sshClient struct {
	pool *sshpool.Pool
}

func NewSHHClient() (*sshClient, error) {
	config := &ssh.ClientConfig{
		User:            defaultSSHUser,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         time.Duration(60) * time.Second,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(keys.SshSigner)},
	}
	c := &sshClient{
		pool: sshpool.New(config),
	}
	return c, nil
}

// Close closes all SSH Pool.
func (c *sshClient) Close() error {
	if c == nil {
		return nil
	}
	return c.pool.Close()
}

func (c *sshClient) Run(addr string, cmd string) *RunResult {
	result := &RunResult{
		Command:  cmd,
		ExitCode: -1,
	}
	if addr == "" || cmd == "" {
		result.Stderr = errors.Reason("Attempt to run ssh command with wrong arguments").Err().Error()
		return result
	}
	host := net.JoinHostPort(addr, strconv.Itoa(22))
	sc, err := c.pool.Get(host)
	if err != nil {
		result.Stderr = errors.Annotate(err, "run ssh command").Err().Error()
		return result
	}
	defer c.pool.Put(host, sc)
	err = internalSSHRun(cmd, sc, result)
	if err != nil {
		result.Stderr = errors.Annotate(err, "run ssh command").Err().Error()
	} else {
		log.Printf("Run SSH Command: %s; ExitCode: %d; Stdout: %s\n", result.Command, result.ExitCode, result.Stdout)
	}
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

	result.Stdout = readBuffer(stdOut)
	result.Stderr = readBuffer(stdErr)
	if err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok {
			result.ExitCode = exitErr.ExitStatus()
		}
	} else {
		result.ExitCode = 0
	}
	return err
}

func readBuffer(b bytes.Buffer) string {
	var result string
	if b.Len() > 0 {
		for {
			line, err := b.ReadString('\n')
			result += line
			if err != nil {
				if err == io.EOF {
					break
				}
				log.Printf("Error while reading the buffer: %s\n", err)
			}
			// if reading finished then stop reading buffer
			if b.Len() == 0 {
				break
			}
		}
	}
	return result
}
