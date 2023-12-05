package main

import (
	"fmt"
	"os"

	"github.com/danjacques/gofslock/fslock"
)

func main() {
	h, err := fslock.Lock(os.Args[1])
	if err == fslock.ErrLockHeld {
		fmt.Println("lock is held")
	} else if err != nil {
		fmt.Println("Unexpected error:", err)
	} else {
		fmt.Println("lock is not held")
		h.Unlock()
	}
}
