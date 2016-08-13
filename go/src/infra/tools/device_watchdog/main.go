// +build android

package main

import (
	"flag"
	_ "golang.org/x/mobile/app" // Needed for magical logcat logging.
	"io/ioutil"
	"log"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func daemonize() (int, error) {
	ret, _, errno := syscall.Syscall(syscall.SYS_FORK, 0, 0, 0)
	pid := int(ret)
	if errno != 0 {
		return -1, errno
	}
	if pid > 0 {
		return pid, nil
	}

	_, err := syscall.Setsid()
	if err != nil {
		return -1, err
	}
	log.Printf("new sid\n")
	os.Chdir("/")

	f, err := os.Create("/dev/null")
	if err != nil {
		return -1, err
	}
	fd := f.Fd()
	syscall.Dup2(int(fd), int(os.Stdin.Fd()))
	syscall.Dup2(int(fd), int(os.Stdout.Fd()))
	syscall.Dup2(int(fd), int(os.Stderr.Fd()))

	return pid, nil
}

func getDeviceUptime() float64 {
	bytes, err := ioutil.ReadFile("/proc/uptime")
	if err != nil {
		panic(err)
	}
	uptimeStr := strings.Fields(string(bytes))[0]
	uptime, err := strconv.ParseFloat(uptimeStr, 64)
	if err != nil {
		panic(err)
	}
	return uptime
}

func rebootDevice() {
	err := ioutil.WriteFile("/proc/sysrq-trigger", []byte("b"), 0644)
	if err != nil {
		panic(err)
	}
	panic("I just rebooted. How am I still alive?\n")
}

func main() {

	maxUptimeFlag := flag.Int("max-uptime", 120, "Maximum uptime in minutes before a reboot is triggered.")
	flag.Parse()

	pid, err := daemonize()
	if err != nil {
		log.Fatal(err)
	}
	if pid > 0 {
		log.Printf("Child spawned with pid %d, exiting parent\n", pid)
		os.Exit(0)
	}

	maxUptime := float64(*maxUptimeFlag)
	for {
		uptime := getDeviceUptime() / 60

		if uptime > maxUptime {
			log.Printf("Max uptime exceeded: (%.2f > %.0f)\n", uptime, maxUptime)
			rebootDevice()
		} else {
			log.Printf("No need to reboot, uptime < max_uptime: (%.2f < %.2f)\n", uptime, maxUptime)
		}
		time.Sleep(5 * time.Second)
	}
}
