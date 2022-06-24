package json

import (
	"fmt"
	"os"
	"strings"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
	pb "go.chromium.org/chromiumos/config/go/test/api"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func MarshallToFile(filename string, message proto.Message) {
	f, err := os.Create(filename)
	check(err)
	defer f.Close()

	m := jsonpb.Marshaler{Indent: "  "}
	err = m.Marshal(f, message)
	check(err)
}

func MarshallToString(message proto.Message) string {
	m := jsonpb.Marshaler{Indent: "  "}
	js, err := m.MarshalToString(message)
	check(err)
	return js
}

func main() {
	msg := &pb.Person{
		Name:    "Allen",
		Age:     30,
		Married: true,
		Number:  &pb.Person_F{float32(14500.6)},
	}

	m := jsonpb.Marshaler{}
	js, err := m.MarshalToString(msg)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("json output ==> %v\n", js)

	msg2 := &pb.Person{}
	if err := jsonpb.Unmarshal(strings.NewReader(js), msg2); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%+v\n", proto.MarshalTextString(msg2))
}
