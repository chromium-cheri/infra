package main

import (
	"flag"
	"fmt"
	"infra/fleet/lib/net/ping"
)

func main() {
	var usage = `
Usage:

	lping host1 host2 hostN
`

	flag.Usage = func() {
		fmt.Print(usage)
	}

	flag.Parse()

	if flag.NArg() == 0 {
		flag.Usage()
		return
	}
	hosts := flag.Args()
	fmt.Println(hosts)
	for host := range hosts {
		fmt.Println(ping.Fping(host))
	}
}
