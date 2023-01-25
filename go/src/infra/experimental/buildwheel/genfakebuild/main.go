package main

import (
	"fmt"
	"os"

	bbpb "go.chromium.org/luci/buildbucket/proto"
	"google.golang.org/protobuf/proto"
)

func check(err error) {
	if err != nil {
		fmt.Printf("Error: %s\n", err)
		panic(err)
	}
}

func write(filename string, content []byte) {
	f, err := os.Create(filename)
	check(err)
	defer f.Close()

	wout, err := f.Write(content)
	check(err)
	fmt.Printf("Write %d bytes\n", wout)

	f.Sync()
}

func main() {
	pb := &bbpb.Build{
		Id: 1,
		Builder: &bbpb.BuilderID{
			Project: "infra",
			// other fields
		},
		// other fields
	}
	pb = &bbpb.Build{}
	out, err := proto.Marshal(pb)
	check(err)

	// write 'out' to a file on disk
	write("fakebuildbinary", out)
}
