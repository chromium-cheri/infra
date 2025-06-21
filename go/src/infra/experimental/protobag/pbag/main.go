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

	laggingContainer := &LaggingContainer{}
	if err := proto.Unmarshal(ogData, laggingContainer); err != nil {
		panic(err)
	}

	fmt.Printf("parsed as LaggingContainer: %+v\n", laggingContainer)

	parsed, err := protobag.Parse(
		laggingContainer.Opts,
		((*LaggingOptions)(nil)).ProtoReflect().Descriptor())
	if err != nil {
		panic(err)
	}
	for _, entries := range parsed.GroupByField() {
		name := string(entries[0].Name)
		if name == "" {
			name = fmt.Sprint(entries[0].Number)
		}
		fmt.Printf("parsed[%s]:\n", name)
		for _, entry := range entries {
			fmt.Printf("  %+v\n", entry)
		}
	}

	output := &LaggingContainer{Opts: parsed.ToProtoBag(false)}
	newGData := must(proto.Marshal(output))

	roundTripMsg := &Container{}
	if err := proto.Unmarshal(newGData, roundTripMsg); err != nil {
		panic(err)
	}

	diff := cmp.Diff(realMsg, roundTripMsg, protocmp.Transform())
	if diff != "" {
		fmt.Printf("got diff\n:%s", diff)
	} else {
		fmt.Println("semdiff OK")
	}

	if diff := cmp.Diff(ogData, newGData); diff != "" {
		fmt.Printf("got bindiff\n:%s", diff)
	} else {
		fmt.Println("bindiff OK")
	}

}
