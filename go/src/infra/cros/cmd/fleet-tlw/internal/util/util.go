package util

import (
	"fmt"
	"net"
)

// LookupHost is a helper function that looks up the IP address of the provided
// host by using the local resolver.
func LookupHost(hostname string) (string, error) {
	addrs, err := net.LookupHost(hostname)
	if err != nil {
		return "", err
	}
	if len(addrs) == 0 {
		return "", fmt.Errorf("No IP addresses found for %s", hostname)
	}
	return addrs[0], nil
}
