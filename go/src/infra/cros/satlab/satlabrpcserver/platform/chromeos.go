package platform

import (
	"context"
	"log"
	"os/exec"

	"infra/cros/satlab/satlabrpcserver/utils"
	"infra/cros/satlab/satlabrpcserver/utils/constants"
)

type Chromeos struct {
	hostIdentifier *HostIdentifier
}

func NewChromeosPlatform() IPlatform {
	return &Chromeos{
		hostIdentifier: nil,
	}
}

// GetHostIdentifier get the serial number of the device from VPD.
//
// Use the serial number from the VPD as the host identifier, if no
// serial number is set use the ethernet_mac value.
//
// Once a value has been read from the VPD cache it in memory for all
// future calls, the identifier should not change hitting the VPD
// can be slow/error prone.
func (c *Chromeos) GetHostIdentifier(ctx context.Context) (string, error) {
	if c.hostIdentifier != nil {
		return c.hostIdentifier.value, nil
	}

	for _, key := range []string{constants.VPD_KEY_SERIAL_NUMBER, constants.VPD_KEY_ETHERNET_MAC} {
		cmd := exec.CommandContext(ctx, "vpd", "-g", key)
		out, err := cmd.Output()
		if err != nil {
			log.Printf("got host identifier by `%v`", key)
			continue
		}
		c.hostIdentifier = &HostIdentifier{value: string(out)}
		return c.hostIdentifier.value, nil
	}

	return "", utils.HostIdentifierNotFound
}
