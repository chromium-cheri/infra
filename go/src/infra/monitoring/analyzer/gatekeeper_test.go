package analyzer

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFlatten(t *testing.T) {
	dir, err := filepath.Abs(filepath.Dir(os.Args[0]))
	if err != nil {
		t.Errorf("err: %v", err)
	}
	fmt.Println(dir)

	cmd := exec.Command("../../../../../build/scripts/slave/gatekeeper_ng_config.py")
	var outb, errb bytes.Buffer
	cmd.Stdout = &outb
	cmd.Stderr = &errb
	err = cmd.Run()
	if err != nil {
		t.Errorf("err: %v", err)
	}
	fmt.Println("out:", outb.String(), "err:", errb.String())
	/*
		out, err := cmd.Output()
		if err != nil {
			t.Errorf("Error getting stdout: %v", err)
		}
		fmt.Printf("out: %s", out)
	*/
}
