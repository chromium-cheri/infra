package protobag

import (
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

type Entry struct {
	Name   protoreflect.Name
	Number protowire.Number
	Type   protowire.Type

	// True iff this field matches the s
	Known bool

	// If `Type` is protowire.StartGroupType, then each `Data` will already end
	// with a matching EndGroupType.
	Data protoreflect.RawFields
}

type Parsed []*Entry

func (p Parsed) GroupByField() map[protowire.Number]Parsed {
	ret := map[protowire.Number]Parsed{}
	for _, entry := range p {
		ret[entry.Number] = append(ret[entry.Number], entry)
	}
	return ret
}

func (p Parsed) toRaw(removeUnknown bool) protoreflect.RawFields {
	estSize := 0
	for _, entry := range p {
		if removeUnknown && !entry.Known {
			continue
		}
		// add tag + data
		estSize += 8 + len(entry.Data)
	}
	buf := make(protoreflect.RawFields, 0, estSize)
	for _, entry := range p {
		if removeUnknown && !entry.Known {
			continue
		}
		buf = protowire.AppendTag(buf, entry.Number, entry.Type)
		buf = append(buf, entry.Data...)
	}

	return buf
}

func (p Parsed) ToProtoBag(removeUnknown bool) *ProtoBag {
	ret := &ProtoBag{}
	ret.ProtoReflect().SetUnknown(p.toRaw(removeUnknown))
	return ret
}

func (p Parsed) ToAny(target proto.Message, removeUnknown bool) error {
	// requires encoding and then decoding the data again
	//
	// ultimately this well be re-ecoded AGAIN to send it back to a client.
	return proto.Unmarshal(p.toRaw(removeUnknown), target)
}

var toWireType = map[protoreflect.Kind]protowire.Type{
	protoreflect.BoolKind:   protowire.VarintType,
	protoreflect.EnumKind:   protowire.VarintType,
	protoreflect.Int32Kind:  protowire.VarintType,
	protoreflect.Uint32Kind: protowire.VarintType,
	protoreflect.Int64Kind:  protowire.VarintType,
	protoreflect.Uint64Kind: protowire.VarintType,
	protoreflect.Sint32Kind: protowire.VarintType,
	protoreflect.Sint64Kind: protowire.VarintType,

	protoreflect.FloatKind:    protowire.Fixed32Type,
	protoreflect.Sfixed32Kind: protowire.Fixed32Type,
	protoreflect.Fixed32Kind:  protowire.Fixed32Type,

	protoreflect.Sfixed64Kind: protowire.Fixed64Type,
	protoreflect.Fixed64Kind:  protowire.Fixed64Type,
	protoreflect.DoubleKind:   protowire.Fixed64Type,

	protoreflect.StringKind:  protowire.BytesType,
	protoreflect.BytesKind:   protowire.BytesType,
	protoreflect.MessageKind: protowire.BytesType,

	protoreflect.GroupKind: protowire.StartGroupType,
}

func consumeField(b protoreflect.RawFields) (num protowire.Number, typ protowire.Type, data protoreflect.RawFields, rest protoreflect.RawFields, err error) {
	num, typ, n := protowire.ConsumeTag(b)
	if n < 0 {
		return 0, 0, nil, nil, protowire.ParseError(n)
	}
	m := protowire.ConsumeFieldValue(num, typ, b[n:])
	if m < 0 {
		return 0, 0, nil, nil, protowire.ParseError(m)
	}
	return num, typ, b[n : n+m], b[n+m:], nil
}

// ParseProtobag parses a ProtoBag from your deserialized message using the
// top-level fields in `desc` to find known fields.
//
// A field in the ProtoBag is known if it shares the same field tag, and wire
// type as a field in `desc`. The content of that field is NOT validated/parsed.
//
// In the case of a cardinality mismatch (e.g. desc says a field is singular,
// but `bag` contains multiple entries), the additional entries are added to
// `unknown`.
//
// If `bag` contains tags which don't match (or are missing from) `desc`,
// `unknown` will contain an entry for each:
//   - `Tag.Name` will be "" if the field is entirely missing from `desc`,
//     otherwise it will be the name implied by the tag.
func Parse(bag *ProtoBag, desc protoreflect.MessageDescriptor) (parsed Parsed, err error) {
	return parseImpl(bag.ProtoReflect().GetUnknown(), desc.Fields())
}

func ParseAny(msg proto.Message) (parsed Parsed, err error) {
	raw, err := proto.Marshal(msg)
	if err != nil {
		return nil, err
	}
	return parseImpl(raw, msg.ProtoReflect().Descriptor().Fields())
}

func parseImpl(raw protoreflect.RawFields, fields protoreflect.FieldDescriptors) (parsed Parsed, err error) {
	for len(raw) > 0 {
		var tagN protowire.Number
		var typ protowire.Type
		var data protoreflect.RawFields
		tagN, typ, data, raw, err = consumeField(raw)
		if err != nil {
			return nil, err
		}

		entry := &Entry{
			Number: tagN,
			Type:   typ,
			Data:   data,
		}
		fd := fields.ByNumber(tagN)
		if fd != nil {
			entry.Name = fd.Name()
			if expected, ok := toWireType[fd.Kind()]; ok && expected == typ {
				entry.Known = true
			}
		}
		parsed = append(parsed, entry)
	}
	return
}
