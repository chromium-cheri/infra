package main

import (
	"log"
	"os"
	"path/filepath"

	"infra/libs/bqschema/tabledef"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
)

func main() {
	src := os.Args[1]

	fd, err := os.Open(src)
	if err != nil {
		log.Fatalf("failed to open: %s", err)
	}
	defer fd.Close()

	var td tabledef.TableDef
	if err := jsonpb.Unmarshal(fd, &td); err != nil {
		log.Fatalf("failed to load JSON: %s", err)
	}

	ext := filepath.Ext(src)
	outPath := src[:len(src)-len(ext)] + ".pb.txt"
	out, err := os.Create(outPath)
	if err != nil {
		log.Fatalf("failed to create %q: %s", outPath, err)
	}

	if err := proto.MarshalText(out, &td); err != nil {
		log.Fatalf("failed to marshal: %s", err)
	}
}
