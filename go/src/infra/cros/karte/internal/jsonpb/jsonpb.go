package jsonpb

import (
	"io"

	"github.com/golang/protobuf/jsonpb"
	"github.com/golang/protobuf/proto"
)

// MarshalIndentToString takes a proto message and marshals it to a string
// with a default level of indentation.
func MarshalIndentToString(m proto.Message) (string, error) {
	marshaller := &jsonpb.Marshaler{
		Indent: "  ",
	}
	return marshaller.MarshalToString(m)
}

// MarshalIndent takes a proto message and marshals with a default level of indentation.
func MarshalIndent(writer io.Writer, m proto.Message) error {
	marshaller := &jsonpb.Marshaler{
		Indent: "  ",
	}
	return marshaller.Marshal(writer, m)
}
