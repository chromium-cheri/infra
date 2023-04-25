package dut_services

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"infra/cros/satlab/satlabrpcserver/utils"
	"infra/cros/satlab/satlabrpcserver/utils/constants"
)

type ListFirmwareCommandResponse struct {
	FwId     string                         `json:"fwid"`
	Model    string                         `json:"model"`
	FwUpdate map[string]*ListFirmwareResult `json:"fw_update"`
}

type ListFirmwareResult struct {
	Host        *Host                  `json:"host"`
	Ec          map[string]interface{} `json:"ec"`
	SignatureId string                 `json:"signature_id"`
}

type Host struct {
	Versions *HostVersions `json:"versions"`
}

type HostVersions struct {
	RO string `json:"ro"`
	RW string `json:"rw"`
}

// DUTServicesImpl implement details of IDUTServices
type DUTServicesImpl struct {
	// config store the ssh configuration because we don't need
	// to create the config everytime.
	config ssh.ClientConfig
}

func New() (*DUTServicesImpl, error) {
	// TODO we should read from file, but we don't know the path now.
	signer, err := utils.ReadSSHKey(constants.SSHKeyPath)
	if err != nil {
		return nil, err
	}
	config := ssh.ClientConfig{
		User: constants.SSHUser,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         constants.SSHConnectionTimeout,
	}

	return &DUTServicesImpl{
		config: config,
	}, nil
}

// GetPeripheralInformation get the peripheral information from the given IP
func (d *DUTServicesImpl) GetPeripheralInformation(ctx context.Context, IP string) (string, error) {
	return d.RunCommandOnIP(ctx, IP, constants.GetPeripheralInfoCommand)
}

// RunCommandOnIP send the command to the DUT device and then get the result back
//
// ip which device ip want to execute the command.
// cmd which command want to be executed.
// TODO: consider one thing if the command was executed failed should be an error?
func (d *DUTServicesImpl) RunCommandOnIP(ctx context.Context, IP string, cmd string) (res string, err error) {
	client, err := utils.RetrySSHConnect(ctx, IP, &d.config, constants.SSHMaxRetry, constants.SSHConnectionTimeout+time.Second)
	if err != nil {
		log.Printf("Can't create a ssh client %v", err)
		return "", err
	}
	defer func(client *ssh.Client) {
		err := client.Close()
		if err != nil {
			log.Printf("Can't close a ssh client, %v", err)
		}
	}(client)

	session, err := client.NewSession()
	if err != nil {
		log.Printf("Can't create a ssh session, %v", err)
		return "", err
	}
	defer func(session *ssh.Session) {
		err := session.Close()
		// BUG: https://github.com/golang/go/issues/38115
		if err != nil && err != io.EOF {
			log.Printf("Can't close a ssh session, %v", err)
		}
	}(session)

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
		var out bytes.Buffer
		var outErr bytes.Buffer
		session.Stdout = &out
		session.Stderr = &outErr

		err = session.Run(cmd)
		if err != nil {
			return "", err
		}

		if outErr.Len() != 0 {
			return "", errors.New(outErr.String())
		}

		return out.String(), nil
	}
}

// RunCommandOnIPs send the command to DUT devices and then get the result back
//
// ips the list of ip which want to execute the command.
// cmd which command want to be executed.
func (d *DUTServicesImpl) RunCommandOnIPs(ctx context.Context, IPs []string, cmd string) ([]*utils.SSHResult, error) {
	log.Printf("RunCommandOnIPs")
	ch := make(chan utils.SSHResult)

	var wg sync.WaitGroup

	for _, IP := range IPs {
		wg.Add(1)
		go func(IP string) {
			defer wg.Done()
			out, err := d.RunCommandOnIP(ctx, IP, cmd)
			ch <- utils.SSHResult{
				IP:    IP,
				Value: out,
				Error: err,
			}
		}(IP)
	}

	go func() {
		wg.Wait()
		close(ch)
	}()

	var res []*utils.SSHResult
	for data := range ch {
		res = append(res, &data)
	}

	return res, nil
}
