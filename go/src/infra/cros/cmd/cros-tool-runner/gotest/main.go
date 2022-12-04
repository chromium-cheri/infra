package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"io/ioutil"

	"go.chromium.org/luci/common/errors"
	"go.starlark.net/lib/proto"
	"google.golang.org/protobuf/encoding/prototext"
)

func main() {
	fmt.Println("Hello, World!")
	cr := "eJy1kE1OwzAQhZUFQliqqLJk2QViM3HiNKRwEnZo/CPHkuuJPFMQEgflOLRwATbsvsV735OeelD3aid4EuoEWTpXkySHGdxS6RiAF6wehm3T3qqNulkrvSVOVLbN3VejXiI/a/0bJQYJLJApsv6heiolVH3ueG16Y2AYYOj1aPbeTBbB4TjD3s4Idp4szG7yZuzN4dEd2s9FZL3IWTCVHJg7R3XtIlHM4cxHbSu9c/iP9d21uqoB/Yd5UhuqKaaC+fVibf/81zcQ521H"
	pb, err := decompress(cr)
	if err != nil {
		return
	}

	fmt.Printf(string(pb))
	// r1 := &skylab_test_runner.Result{}
	// unmarshaller := protojson.UnmarshalOptions{AllowPartial: true}
	// err = unmarshaller.Unmarshal(pb, r1)
	// if err != nil {
	// 	fmt.Println("err 1")
	// }

	if err := proto.Unmarshal(pb, &r); err != nil {
		return
	}
	fmt.Print(r1)

	marshaller := prototext.MarshalOptions{Multiline: true, Indent: "  "}
	bytes, err := marshaller.Marshal(r1)
	if err != nil {
		return
	}

	fmt.Printf(string(bytes))

}

func decompress(from string) ([]byte, error) {
	bs, err := base64.StdEncoding.DecodeString(from)
	if err != nil {
		return nil, errors.Annotate(err, "decompress").Err()
	}
	reader, err := zlib.NewReader(bytes.NewReader(bs))
	if err != nil {
		return nil, errors.Annotate(err, "decompress").Err()
	}
	bs, err = ioutil.ReadAll(reader)
	if err != nil {
		return nil, errors.Annotate(err, "decompress").Err()
	}
	return bs, nil
}
