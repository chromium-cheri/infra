package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"os"

	"infra/appengine/chromium_build_stats/ninjalog"
)

var ninjaLog = flag.String("ninjalog", "", "")
var projectID = flag.String("project-id","","")

func getHexID(size int) string {
	buf := make([]byte, size)
	rand.Read(buf)
	return hex.EncodeToString(buf)
}

func main() {
	flag.Parse()

	buf, err := os.ReadFile(*ninjaLog)
	if err != nil {
		panic(err)
	}

	logs, err := ninjalog.Parse(*ninjaLog, bytes.NewBuffer(buf))
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	err = ninjalog.UploadTrace(ctx, *projectID,"build",logs)
	if err != nil {
		panic(err)
	}
}
