package protoradix

// This is adapted from the MIT licensed code at:
//
//	https://github.com/armon/go-radix/blob/54df44f2176c4a553657a4f0dbe6fdb108288be3/radix_test.go

import (
	crand "crypto/rand"
	"fmt"
	"sort"
	"sync"
	"testing"

	"go.chromium.org/luci/common/testing/truth"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/check"
	"go.chromium.org/luci/common/testing/truth/should"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
)

var empty = &TestValue{}

func TestTwo(t *testing.T) {
	r := &Tree[*TestValue]{}

	keys := []string{"hello", "hiplop", "herp"}

	for _, key := range keys {
		old, ok := r.Insert(key, empty)
		assert.That(t, ok, should.BeFalse)
		assert.Loosely(t, old, should.BeNil)
	}

	p, err := r.ToProto()
	assert.NoErr(t, err)
	t.Log(protojson.Format(p))

	for _, key := range keys {
		_, ok := r.Get(key)
		assert.That(t, ok, should.BeTrue, truth.Explain(key))
	}
}

func TestRadix(t *testing.T) {
	var minVal, maxVal string
	r := &Tree[*TestValue]{}
	inp := make(map[string]*TestValue)
	for i := range 10000 {
		gen := generateUUID()
		v := TestValue_builder{
			Ival: proto.Uint64(uint64(i)),
		}.Build()
		inp[gen] = v
		r.Insert(gen, v)

		_, ok := r.Get(gen)
		if !check.That(t, ok, should.BeTrue) {
			p, _ := r.ToProto()
			t.Log(protojson.Format(p))
			t.Fatal(gen)
		}

		if gen < minVal || i == 0 {
			minVal = gen
		}
		if gen > maxVal || i == 0 {
			maxVal = gen
		}
	}

	assert.That(t, r.Len(), should.Equal(len(inp)))

	for k, v := range inp {
		out, ok := r.Get(k)
		if !check.That(t, ok, should.BeTrue) {
			p, _ := r.ToProto()
			t.Log(protojson.Format(p))
			t.Fatal(k)
		}
		assert.That(t, out, should.Match(v))
	}

	// Check minVal and maxVal
	outMin, _, _ := r.Minimum()
	assert.That(t, outMin.String(), should.Match(minVal))

	outMax, _, _ := r.Maximum()
	assert.That(t, outMax.String(), should.Match(maxVal))

	p, err := r.ToProto()
	assert.NoErr(t, err)

	r2, err := FromProto[*TestValue](p)
	assert.NoErr(t, err)

	for k, v := range inp {
		out, ok := r2.Get(k)
		if !check.That(t, ok, should.BeTrue) {
			p, _ := r2.ToProto()
			t.Log(protojson.Format(p))
			t.Fatal(k)
		}
		assert.That(t, out, should.Match(v))
	}
	assert.That(t, r2.Len(), should.Equal(r.Len()))

	for k, v := range inp {
		out, ok := r.Delete(k)
		assert.That(t, ok, should.BeTrue)
		assert.That(t, out, should.Match(v))
	}
	assert.That(t, r.Len(), should.Equal(0))
}

func TestRoot(t *testing.T) {
	r := &Tree[*TestValue]{}
	_, ok := r.Delete("")
	assert.That(t, ok, should.BeFalse)

	_, ok = r.Insert("", TestValue_builder{
		Extra: proto.String("yes"),
	}.Build())
	assert.That(t, ok, should.BeFalse)

	val, ok := r.Get("")
	assert.That(t, ok, should.BeTrue)
	assert.That(t, val.GetExtra(), should.Equal("yes"))

	val, ok = r.Delete("")
	assert.That(t, ok, should.BeTrue)
	assert.That(t, val.GetExtra(), should.Equal("yes"))
}

func TestDelete(t *testing.T) {
	r := &Tree[*TestValue]{}

	v := TestValue_builder{
		Extra: proto.String("yes"),
	}.Build()

	s := []string{"", "A", "AB"}

	for _, ss := range s {
		r.Insert(ss, v)
	}

	for _, ss := range s {
		_, ok := r.Delete(ss)
		assert.That(t, ok, should.BeTrue, truth.Explain(ss))
	}
}

func TestDeletePrefix(t *testing.T) {
	type exp struct {
		inp        []string
		prefix     string
		out        []string
		numDeleted int
	}

	cases := []exp{
		{[]string{"", "A", "AB", "ABC", "R", "S"}, "A", []string{"", "R", "S"}, 3},
		{[]string{"", "A", "AB", "ABC", "R", "S"}, "ABC", []string{"", "A", "AB", "R", "S"}, 1},
		{[]string{"", "A", "AB", "ABC", "R", "S"}, "", []string{}, 6},
		{[]string{"", "A", "AB", "ABC", "R", "S"}, "S", []string{"", "A", "AB", "ABC", "R"}, 1},
		{[]string{"", "A", "AB", "ABC", "R", "S"}, "SS", []string{"", "A", "AB", "ABC", "R", "S"}, 0},
	}

	for i, test := range cases {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			r := &Tree[*TestValue]{}
			for _, ss := range test.inp {
				r.Insert(ss, empty)
			}

			deleted := r.DeletePrefix(test.prefix)
			assert.That(t, deleted, should.Equal(test.numDeleted))

			out := []string{}
			r.Walk(func(s Key, v *TestValue) bool {
				out = append(out, s.String())
				return false
			})

			assert.That(t, out, should.Match(test.out))
			assert.That(t, r.Len(), should.Equal(len(test.out)))
		})
	}
}

func TestLongestPrefix(t *testing.T) {
	r := &Tree[*TestValue]{}

	keys := []string{
		"",
		"foo",
		"foobar",
		"foobarbaz",
		"foobarbazzip",
		"foozip",
	}
	for _, k := range keys {
		r.Insert(k, empty)
	}
	assert.That(t, r.Len(), should.Equal(len(keys)))
	p, _ := r.ToProto()
	t.Log(protojson.Format(p))

	type exp struct {
		inp string
		out string
	}
	cases := []exp{
		{"a", ""},
		{"abc", ""},
		{"fo", ""},
		{"foo", "foo"},
		{"foob", "foo"},
		{"foobar", "foobar"},
		{"foobarba", "foobar"},
		{"foobarbaz", "foobarbaz"},
		{"foobarbazzi", "foobarbaz"},
		{"foobarbazzip", "foobarbazzip"},
		{"foozi", "foo"},
		{"foozip", "foozip"},
		{"foozipzap", "foozip"},
	}
	for i, test := range cases {
		m, _, ok := r.LongestPrefix(test.inp)
		assert.That(t, ok, should.BeTrue, truth.LineContext(), truth.Explain("%d: %v", i, test))
		assert.That(t, m.String(), should.Match(test.out), truth.LineContext(), truth.Explain("%d: %v", i, test))
	}
}

func TestWalkPrefix(t *testing.T) {
	r := &Tree[*TestValue]{}

	keys := []string{
		"foobar",
		"foo/bar/baz",
		"foo/baz/bar",
		"foo/zip/zap",
		"zipzap",
	}
	for _, k := range keys {
		r.Insert(k, empty)
	}
	if r.Len() != len(keys) {
		t.Fatalf("bad len: %v %v", r.Len(), len(keys))
	}

	type exp struct {
		inp string
		out []string
	}
	cases := []exp{
		{
			"f",
			[]string{"foobar", "foo/bar/baz", "foo/baz/bar", "foo/zip/zap"},
		},
		{
			"foo",
			[]string{"foobar", "foo/bar/baz", "foo/baz/bar", "foo/zip/zap"},
		},
		{
			"foob",
			[]string{"foobar"},
		},
		{
			"foo/",
			[]string{"foo/bar/baz", "foo/baz/bar", "foo/zip/zap"},
		},
		{
			"foo/b",
			[]string{"foo/bar/baz", "foo/baz/bar"},
		},
		{
			"foo/ba",
			[]string{"foo/bar/baz", "foo/baz/bar"},
		},
		{
			"foo/bar",
			[]string{"foo/bar/baz"},
		},
		{
			"foo/bar/baz",
			[]string{"foo/bar/baz"},
		},
		{
			"foo/bar/bazoo",
			[]string{},
		},
		{
			"z",
			[]string{"zipzap"},
		},
	}

	for _, test := range cases {
		out := []string{}
		r.WalkPrefix(test.inp, func(s Key, v *TestValue) bool {
			out = append(out, s.String())
			return false
		})
		sort.Strings(out)
		sort.Strings(test.out)
		assert.That(t, out, should.Match(test.out))
	}
}

func TestWalkPath(t *testing.T) {
	r := &Tree[*TestValue]{}

	keys := []string{
		"foo",
		"foo/bar",
		"foo/bar/baz",
		"foo/baz/bar",
		"foo/zip/zap",
		"zipzap",
	}
	for _, k := range keys {
		r.Insert(k, empty)
	}
	if r.Len() != len(keys) {
		t.Fatalf("bad len: %v %v", r.Len(), len(keys))
	}

	type exp struct {
		inp string
		out []string
	}
	cases := []exp{
		{
			"f",
			[]string{},
		},
		{
			"foo",
			[]string{"foo"},
		},
		{
			"foo/",
			[]string{"foo"},
		},
		{
			"foo/ba",
			[]string{"foo"},
		},
		{
			"foo/bar",
			[]string{"foo", "foo/bar"},
		},
		{
			"foo/bar/baz",
			[]string{"foo", "foo/bar", "foo/bar/baz"},
		},
		{
			"foo/bar/bazoo",
			[]string{"foo", "foo/bar", "foo/bar/baz"},
		},
		{
			"z",
			[]string{},
		},
	}

	for _, test := range cases {
		out := []string{}
		r.WalkPath(test.inp, func(s Key, v *TestValue) bool {
			out = append(out, s.String())
			return false
		})
		sort.Strings(out)
		sort.Strings(test.out)
		assert.That(t, out, should.Match(test.out))
	}
}

func TestWalkDelete(t *testing.T) {
	r := &Tree[*TestValue]{}
	r.Insert("init0/0", empty)
	r.Insert("init0/1", empty)
	r.Insert("init0/2", empty)
	r.Insert("init0/3", empty)
	r.Insert("init1/0", empty)
	r.Insert("init1/1", empty)
	r.Insert("init1/2", empty)
	r.Insert("init1/3", empty)
	r.Insert("init2", empty)

	hits := 0
	deleteFn := func(s Key, v *TestValue) bool {
		hits++
		r.Delete(s.String())
		return false
	}

	r.WalkPrefix("init1", deleteFn)
	assert.That(t, hits, should.Equal(4))

	for _, s := range []string{"init0/0", "init0/1", "init0/2", "init0/3", "init2"} {
		_, ok := r.Get(s)
		assert.That(t, ok, should.BeTrue)
	}
	if check.That(t, r.Len(), should.Equal(5)) {
		t.Log(r.ToMap())
	}

	r.Walk(deleteFn)
	if check.That(t, r.Len(), should.Equal(0)) {
		t.Log(r.ToMap())
	}
}

// generateUUID is used to generate a random UUID
func generateUUID() string {
	buf := make([]byte, 16)
	if _, err := crand.Read(buf); err != nil {
		panic(fmt.Errorf("failed to read random bytes: %v", err))
	}

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%12x",
		buf[0:4],
		buf[4:6],
		buf[6:8],
		buf[8:10],
		buf[10:16])
}

func BenchmarkInsertNoPool(b *testing.B) {
	// clear the pool
	nodePool = map[protoreflect.MessageDescriptor]*sync.Pool{}
	benchmarkInsert(b)
}

func BenchmarkInsertWithPool(b *testing.B) {
	nodePool := getNodePool[*TestValue]()
	for range b.N {
		nodePool.Put(&node[*TestValue]{})
	}
	benchmarkInsert(b)
}

func benchmarkInsert(b *testing.B) {
	r := &Tree[*TestValue]{}

	toInsert := make([]string, b.N)
	for i := range b.N {
		toInsert[i] = generateUUID()
	}
	sort.Strings(toInsert)

	b.ReportAllocs()
	b.ResetTimer()
	for _, val := range toInsert {
		_, existed := r.Insert(val, empty)
		if existed {
			b.Fatal("bad")
		}
	}
}

func BenchmarkGet(b *testing.B) {
	// clear the pool
	nodePool = map[protoreflect.MessageDescriptor]*sync.Pool{}

	r := &Tree[*TestValue]{}

	toInsert := make([]string, b.N)
	for i := range b.N {
		uuid := generateUUID()
		r.Insert(uuid, &TestValue{})
		toInsert[i] = uuid
	}
	sort.Strings(toInsert)

	b.ReportAllocs()
	b.ResetTimer()
	for _, val := range toInsert {
		_, exists := r.Get(val)
		if !exists {
			b.Fatal("bad")
		}
	}
}
