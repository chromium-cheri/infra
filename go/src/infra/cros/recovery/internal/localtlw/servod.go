package localtlw

import (
	"context"
	"io"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/chromiumos/config/go/api/test/tls"
	"go.chromium.org/luci/common/errors"
	"golang.org/x/crypto/ssh"

	xmlrpc_value "go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"infra/cros/recovery/internal/xmlrpc"
	"infra/cros/recovery/tlw"
)

// Get ssh client config for our connection
// SSH config will use 2 authentication strategies: by key and by password
func sshConfig() *ssh.ClientConfig {
	config := ssh.ClientConfig{
		User:            "root",
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         time.Duration(60) * time.Second,
		Auth:            []ssh.AuthMethod{ssh.PublicKeys(SSHSigner)},
	}

	return &config
}

// TODO (otabek@) rewrite the logic to communicate with services and wrap it to the pool type with close option

// Handle local client connections and tunnel data to the remote serverq
// Will use io.Copy - http://golang.org/pkg/io/#Copy
func handleClient(client net.Conn, remote net.Conn) {
	defer client.Close()
	chDone := make(chan bool)

	// Start remote -> local data transfer
	go func() {
		_, err := io.Copy(client, remote)
		if err != nil {
			log.Println("error while copy remote->local:", err)
		}
		chDone <- true
	}()

	// Start local -> remote data transfer
	go func() {
		_, err := io.Copy(remote, client)
		if err != nil {
			log.Println(err)
		}
		chDone <- true
	}()

	<-chDone
}

func (c *sshClient) restartServod(ctx context.Context, dut *tlw.Dut) error {
	if dut.ServoHost == nil {
		return errors.Reason("Servo host config missed").Err()
	}
	host := net.JoinHostPort(dut.ServoHost.Name, strconv.Itoa(22))
	for a := 0; a < 2; a++ {
		r := c.Run(host, "status servod")
		if r.ExitCode != 0 {
			return errors.Reason("Fail to run command to get status of servod").Err()
		}
		log.Printf("Servod status: %s", r.Stdout)
		if strings.Contains(r.Stdout, "servod stop/waiting") {
			// servod is not running yet. Starting...
			r := c.Run(host, "start servod")
			if r.ExitCode != 0 {
				return errors.Reason("Fail to run command to get status of servod").Err()
			}
			time.Sleep(60 * time.Second)
		} else {
			// servod is started
			break
		}
	}
	log.Printf("Servod is running...")
	return nil
}

func (c *sshClient) tunnel(ctx context.Context) (*tls.CallServoResponse, error) {
	// Connection settings
	sshAddr := "chromeos1-row4-rack1-host4-servo:22"
	localAddr := "127.0.0.1:0"
	remoteAddr := "127.0.0.1:9999"

	// Build SSH client configuration
	cfg := sshConfig()

	// Establish connection with SSH server
	conn, err := ssh.Dial("tcp", sshAddr, cfg)
	if err != nil {
		log.Fatalln(err, sshAddr)
	}
	defer conn.Close()

	// Establish connection with remote server
	remote, err := conn.Dial("tcp", remoteAddr)
	if err != nil {
		log.Fatalln(err, remoteAddr)
	}

	// Start local server to forward traffic to remote connection
	local, err := net.Listen("tcp", localAddr)
	if err != nil {
		log.Fatalln(err)
	}
	defer local.Close()

	// Handle incoming connections
	go func() {
		for {
			client, err := local.Accept()
			if err != nil {
				log.Printf("Close local point: %s", err)
			}
			handleClient(client, remote)
		}
	}()
	log.Printf("Started connection to XMLRPC")
	newAddr := local.Addr().String()

	host, portString, err := net.SplitHostPort(newAddr)
	if err != nil {
		return nil, errors.Annotate(err, "Parse new local hostname").Err()
	}
	log.Printf("Data1: %s %s", host, portString)
	port, err := strconv.ParseInt(portString, 10, 32)
	if err != nil {
		return nil, errors.Annotate(err, "Parse new local port").Err()
	}
	servodClient := xmlrpc.New(host, int(port))
	call := xmlrpc.NewCall("get", "serialname")
	val := &xmlrpc.Result{}
	err = servodClient.Run(ctx, call, val)
	if err != nil {
		return nil, errors.Annotate(err, "Run call").Err()
	}
	return convertToCallServoResponse(val)
}

func convertToCallServoResponse(val *xmlrpc.Result) (*tls.CallServoResponse, error) {
	if val == nil {
		return nil, errors.Reason("Response not found").Err()
	}
	switch {
	case val.Boolean != nil:
		return &tls.CallServoResponse{
			Value: &xmlrpc_value.Value{
				ScalarOneof: &xmlrpc_value.Value_Boolean{
					Boolean: *val.Boolean,
				},
			},
			Fault: false,
		}, nil
	case val.Str != nil:
		return &tls.CallServoResponse{
			Value: &xmlrpc_value.Value{
				ScalarOneof: &xmlrpc_value.Value_String_{
					String_: *val.Str,
				},
			},
			Fault: false,
		}, nil
	case val.Double != nil:
		return &tls.CallServoResponse{
			Value: &xmlrpc_value.Value{
				ScalarOneof: &xmlrpc_value.Value_Double{
					Double: *val.Double,
				},
			},
			Fault: false,
		}, nil
	case val.Int != nil:
		return &tls.CallServoResponse{
			Value: &xmlrpc_value.Value{
				ScalarOneof: &xmlrpc_value.Value_Int{
					Int: int32(*val.Int),
				},
			},
			Fault: false,
		}, nil
	default:
		return nil, errors.Reason("Not implemented").Err()
	}
}

// func servodGet(ctx context.Context, command string, *) error
