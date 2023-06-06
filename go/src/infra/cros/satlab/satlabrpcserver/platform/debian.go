package platform

import (
	"context"
	"os/exec"
)

type Debian struct {
	hostIdentifier *HostIdentifier
}

func NewDebianPlatform() IPlatform {
	return &Debian{
		hostIdentifier: nil,
	}
}

// GetHostIdentifier get a stable identifier for the machine
//
// re-install OS changes `/etc/machine-id`
func (d *Debian) GetHostIdentifier(ctx context.Context) (string, error) {
	if d.hostIdentifier != nil {
		return d.hostIdentifier.value, nil
	}

	cmd := exec.CommandContext(ctx, "cat", "/etc/machine-id")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}

	d.hostIdentifier = &HostIdentifier{value: string(out)}
	return d.hostIdentifier.value, nil
}
