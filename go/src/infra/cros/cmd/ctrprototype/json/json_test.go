package json

import (
	"fmt"
	"testing"

	pb "go.chromium.org/chromiumos/config/go/test/api"
)

func TestMarshallToFile(t *testing.T) {
	MarshallToFile("/tmp/my-testcase.json", &pb.Person{
		Name:    "Allen",
		Age:     30,
		Married: true,
		Number:  &pb.Person_F{float32(14500.6)},
	})
}

func TestIntToString(t *testing.T) {
	var a int32 = 8081
	fmt.Println(string(a), fmt.Sprint(a))
}
