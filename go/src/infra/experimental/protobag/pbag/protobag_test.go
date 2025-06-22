package main

import (
	"testing"

	"go.chromium.org/infra/experimental/protobag"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

var (
	exampleMsgBytes    []byte
	laggingOptionsDesc protoreflect.MessageDescriptor
)

func init() {
	exampleMsgBytes = must(proto.Marshal(exampleMsg.Opts))
	laggingOptionsDesc = ((*LaggingOptions)(nil)).ProtoReflect().Descriptor()
}

func BenchmarkPBag(b *testing.B) {
	b.ReportAllocs()

	for range b.N {
		pbag := &protobag.ProtoBag{}
		if err := proto.Unmarshal(exampleMsgBytes, pbag); err != nil {
			b.Fatal(err)
		}

		parsed, err := protobag.Parse(pbag, laggingOptionsDesc)
		if err != nil {
			b.Fatal(err)
		}

		out := must(proto.Marshal(parsed.ToProtoBag(false)))

		if len(out) != len(exampleMsgBytes) {
			b.Fatalf("%d != %d", len(out), len(exampleMsgBytes))
		}
	}
}

func BenchmarkNaive(b *testing.B) {
	b.ReportAllocs()

	for range b.N {
		pbag := &LaggingOptions{}
		if err := proto.Unmarshal(exampleMsgBytes, pbag); err != nil {
			b.Fatal(err)
		}

		parsed, err := protobag.ParseAny(pbag)
		if err != nil {
			b.Fatal(err)
		}

		outMsg := &LaggingOptions{}
		if err := parsed.ToAny(outMsg, false); err != nil {
			b.Fatal(err)
		}

		out := must(proto.Marshal(outMsg))

		if len(out) != 209 { // 209 because Naive is lossy
			b.Fatalf("%d != %d", len(out), len(exampleMsgBytes))
		}
	}
}
