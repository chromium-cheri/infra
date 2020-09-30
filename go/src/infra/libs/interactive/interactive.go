package interactive

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/golang/protobuf/proto"
	"go.chromium.org/luci/common/errors"
	//"github.com/golang/protobuf/protoc-gen-go/descriptor"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// SerialInputProtoV1 takes an empty proto.Message (V1) and prompts stdin for
// input. Returns a proto.Message updated with user input and error.
//
// Prompts stdin for various inputs and then constructs a proto.Message object.
// optional field_behaviour can be used to skip, add default value etc,.
// Note: V1 documentation can be found at https://pkg.go.dev/github.com/golang/protobuf/proto
func SerialInputProtoV1(input io.Reader, m proto.Message) (proto.Message, error) {
	r := proto.MessageReflect(m)
	res, err := serialInput(input, r)
	if err != nil {
		return nil, err
	}
	return res.Interface().(proto.Message), nil
}

//TODO(anushruth): Implement SerialInputProtoV2

func serialInputPrompt(name string, level int, scanner *bufio.Scanner, kind protoreflect.Kind, cardinality protoreflect.Cardinality) (v protoreflect.Value, err error) {
	defer func() {
		// Catch panic and return error. Below code hasn't been thoroughly tested. So :(
		if x := recover(); x != nil {
			err = errors.Reason("Panic: %v", x).Err()
			return
		}
	}()
	switch kind {
	case protoreflect.StringKind:
		switch cardinality {
		case protoreflect.Repeated:
			printTab(level)
			fmt.Print(name, " (csv): ")
			if scanner.Scan() {
				inputs := scanner.Text()
				inputList := strings.Split(inputs, ",")
				for idx, input := range inputList {
					inputList[idx] = strings.TrimSuffix(input, " ")
					inputList[idx] = strings.TrimPrefix(inputList[idx], " ")
				}
				return protoreflect.ValueOf(inputList), nil
			}
		default:
			printTab(level)
			fmt.Print(name, ": ")
			if scanner.Scan() {
				input := scanner.Text()
				if input != "" {
					input = strings.TrimPrefix(input, " ")
					input = strings.TrimSuffix(input, " ")
					return protoreflect.ValueOf(input), nil
				}
			}
		}
	default:
		err = errors.Reason("Unimplemented").Err()
		return
	}
	return
}

func printTab(level int) {
	for i := 0; i < level; i++ {
		fmt.Print("\t")
	}
}

func serialInput(input io.Reader, r protoreflect.Message) (message protoreflect.Message, err error) {
	defer func() {
		// Catch panic and return error. Below code hasn't been thoroughly tested. So :(
		if x := recover(); x != nil {
			err = errors.Reason("Panic: %v", x).Err()
			return
		}
	}()
	message = r.New()
	// Get all the fields
	fls := message.Descriptor().Fields()
	scanner := bufio.NewScanner(input)
	for i := 0; i < fls.Len(); i++ {
		f := fls.Get(i)
		v, err := serialInputPrompt(string(f.Name()), 0, scanner, f.Kind(), f.Cardinality())
		if err == nil {
			message.Set(f, v)
		}
	}
	return message, nil
}
