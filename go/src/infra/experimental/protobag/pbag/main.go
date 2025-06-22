package main

import (
	"fmt"

	"github.com/google/go-cmp/cmp"
	"go.chromium.org/infra/experimental/protobag"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"
	"google.golang.org/protobuf/types/known/structpb"
)

func must[T any](val T, err error) T {
	if err != nil {
		panic(err)
	}
	return val
}

func serverParsePBag(ogData []byte) (protobag.Parsed, []byte) {
	laggingContainerPBag := &LaggingContainerPBag{}
	if err := proto.Unmarshal(ogData, laggingContainerPBag); err != nil {
		panic(err)
	}

	fmt.Printf("parsed as LaggingContainerPBag: %+v\n", laggingContainerPBag)

	parsed, err := protobag.Parse(
		laggingContainerPBag.Opts,
		((*LaggingOptions)(nil)).ProtoReflect().Descriptor())
	if err != nil {
		panic(err)
	}

	output := &LaggingContainerPBag{Opts: parsed.ToProtoBag(false)}
	newGData := must(proto.Marshal(output))

	return parsed, newGData
}

func serverParseNaive(ogData []byte) (protobag.Parsed, []byte) {
	laggingContainer := &LaggingContainerNaive{}
	if err := proto.Unmarshal(ogData, laggingContainer); err != nil {
		panic(err)
	}

	fmt.Printf("parsed as LaggingContainerNaive: %+v\n", laggingContainer)

	parsed, err := protobag.ParseAny(laggingContainer.Opts)
	if err != nil {
		panic(err)
	}

	output := &LaggingContainerNaive{Opts: &LaggingOptions{}}
	if err := parsed.ToAny(output.Opts, false); err != nil {
		panic(err)
	}
	newGData := must(proto.Marshal(output))

	return parsed, newGData
}

func printParsed(prefix string, parsed protobag.Parsed) {
	for _, entries := range parsed.GroupByField() {
		name := string(entries[0].Name)
		if name == "" {
			name = fmt.Sprint(entries[0].Number)
		}
		fmt.Printf("(%s)parsed[%s]:\n", prefix, name)
		for _, entry := range entries {
			fmt.Printf("  %+v\n", entry)
		}
	}
}

func checkRoundTrip(prefix string, realMsg *Container, ogData, newGData []byte) {
	roundTripMsg := &Container{}
	if err := proto.Unmarshal(newGData, roundTripMsg); err != nil {
		panic(err)
	}

	diff := cmp.Diff(realMsg, roundTripMsg, protocmp.Transform())
	if diff != "" {
		fmt.Printf("got diff (%s)\n:%s", prefix, diff)
	} else {
		fmt.Printf("semdiff (%s) OK\n", prefix)
	}

	if diff := cmp.Diff(ogData, newGData); diff != "" {
		fmt.Printf("got bindiff (%s)\n:%s", prefix, diff)
	} else {
		fmt.Printf("bindiff (%s) OK\n", prefix)
	}
}

func main() {
	realMsg := &Container{
		Opts: &Options{
			SomeField: must(structpb.NewStruct(map[string]any{
				"key": map[string]any{"stuff": 100},
			})),
			Another: must(structpb.NewStruct(map[string]any{
				"other": 1234,
				"stuff": "hey",
			})),
			SVal:  proto.String("norf"),
			IVals: []int32{1, 2, 3, 4, 5},
			Mapval: map[string]*structpb.Struct{
				"cool": must(structpb.NewStruct(map[string]any{
					"things": []any{5, 4, "dur", 2, 1},
					"and":    nil,
					"junk":   ":)",
				})),
				"additional": must(structpb.NewStruct(map[string]any{
					"yes": "no",
				})),
			},
		},
	}
	ogData := must(proto.Marshal(realMsg))

	fmt.Printf("generated serialized Container (len=%d)\n", len(ogData))

	laggingContainerPBagParsed, laggingContainerPBagRoundTrip := serverParsePBag(ogData)
	printParsed("pbag", laggingContainerPBagParsed)
	checkRoundTrip("pbag", realMsg, ogData, laggingContainerPBagRoundTrip)

	laggingContainerNaiveParsed, laggingContainerNaiveRoundTrip := serverParseNaive(ogData)
	printParsed("naive", laggingContainerNaiveParsed)
	checkRoundTrip("naive", realMsg, ogData, laggingContainerNaiveRoundTrip)
}
