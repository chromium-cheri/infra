package cmd

import "os/exec"

const cipdCommand = "cipd"

// checkCIPDAvailable returns an error if the cipd command is not
// available.
func checkCIPDAvailable() error {
	return exec.Command(cipdCommand, "version").Run()
}

func setCIPDRef(pkg, ref, target string) error {
	c := exec.Command(cipdCommand, "set-ref", pkg, "-version", target, "-ref", ref)
	_, err := c.Output()
	return err
}
