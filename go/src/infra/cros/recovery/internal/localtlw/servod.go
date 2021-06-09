package localtlw

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"go.chromium.org/luci/common/errors"

	xmlrpc_value "go.chromium.org/chromiumos/config/go/api/test/xmlrpc"
	"infra/cros/recovery/internal/xmlrpc"
	"infra/cros/recovery/tlw"
	"infra/libs/sshpool"
)

type ServodStatus string

const (
	ServodStatusUndefined  ServodStatus = "UNDEFINED"
	ServodStatusRunning    ServodStatus = "RUNNING"
	ServodStatusStopping   ServodStatus = "STOPPING"
	ServodStatusNotRunning ServodStatus = "NOT_RUNNING"
)

type servodManager struct {
	host        string
	port        int
	getStartCmd func() (string, error)
}

func NewServodManager(servoHost string, servodPort int, getStartCmd func() (string, error)) *servodManager {
	return &servodManager{
		host:        servoHost,
		port:        servodPort,
		getStartCmd: getStartCmd,
	}
}

func (s *servodManager) prepare(pool *sshpool.Pool) error {
	for a := 0; a < 3; a++ {
		status, err := s.getStatus(pool)
		if err != nil {
			return err
		}
		switch status {
		case ServodStatusNotRunning:
			err = s.start(pool)
			if err != nil {
				return err
			}
		case ServodStatusStopping:
			// Wait 3 seconds to fully stop the servod
			time.Sleep(3 * time.Second)
		case ServodStatusRunning:
			return nil
		}
	}
	return errors.Reason("start servod %s: fail to start", s.host).Err()
}

func (s *servodManager) getStatus(pool *sshpool.Pool) (ServodStatus, error) {
	cmd := fmt.Sprintf("status servod PORT=%d", s.port)
	r := runSSH(pool, s.host, cmd)
	if r.ExitCode == 0 {
		if strings.Contains(r.Stdout, "start/running") {
			return ServodStatusRunning, nil
		} else if strings.Contains(r.Stdout, "stop/waiting") {
			return ServodStatusStopping, nil
		}
	} else if strings.Contains(r.Stderr, "Unknown instance") {
		return ServodStatusNotRunning, nil
	}
	return ServodStatusUndefined, errors.Reason("servo status %q: fail to check status", s.host).Err()
}

func (s *servodManager) start(pool *sshpool.Pool) error {
	cmd, err := s.getStartCmd()
	if err != nil {
		return err
	}
	r := runSSH(pool, s.host, cmd)
	if r.ExitCode != 0 {
		return errors.Reason("fail to run command to get status of servod").Err()
	}
	// Wait 60 seconds to start servod
	time.Sleep(60 * time.Second)
	return nil
}

func callServod(ctx context.Context, p *proxy, req *tlw.CallServoRequest) (r *tlw.CallServoResponse, err error) {
	newAddr := p.LocalAddr()
	host, portString, err := net.SplitHostPort(newAddr)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q", newAddr).Err()
	}
	port, err := strconv.ParseInt(portString, 10, 32)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q", newAddr).Err()
	}
	c := xmlrpc.New(host, int(port))
	args, err := xmlrpc.UnpackXMLRPCValues(req.Args...)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q", newAddr).Err()
	}
	method := string(req.Method)
	call := xmlrpc.NewCall(method, args...)
	val := &xmlrpc_value.Value{}
	err = c.Run(ctx, call, val)
	if err != nil {
		return nil, errors.Annotate(err, "call servod %q: %s", newAddr, method).Err()
	}
	return &tlw.CallServoResponse{
		Value: val,
		Fault: false,
	}, nil
}
