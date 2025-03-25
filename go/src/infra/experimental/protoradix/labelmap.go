package protoradix

import "math/bits"

// labels is a 256-bit bitmap which is embedded in node[V] in order to figure
// out which node is in which index of .children.
//
// The alternatives are:
//   - don't keep a label map - binary search in .children[X].prefix[0]. This
//     involves many indirections.
//   - keep a label map as []byte where this set of labels is kept in sync with
//     .children[X].prefix[0]. This is slightly faster, but there are at least
//     4 ints worth of overhead for this (len, cap, pointer to byte data,
//     allocated bytes), plus many small allocations, plus an indirection.
//   - use an []edge sequence where each edge is a (label, *node) tuple. This
//     requires 3 ints for the slice, plus an extra int PER EDGE for the label
//     (since Go will pad structs out to the nearest 8 bytes, so a 1-byte label
//     actually occupies 64 bits in the struct). AND you still have to do
//     reallocations and indirection to this slice.
type labels [4]uint64

func (l *labels) find(label byte) (idx int, found bool) {
	which := label / 64
	pos := label % 64
	mask := uint64(1) << pos

	mine := l[which]
	found = (mine & mask) != 0

	switch which {
	case 3:
		idx += bits.OnesCount64(l[2])
		fallthrough
	case 2:
		idx += bits.OnesCount64(l[1])
		fallthrough
	case 1:
		idx += bits.OnesCount64(l[0])
	}

	idx += bits.OnesCount64(mine & (mask - 1))
	return
}

func (l *labels) check(label byte) (found bool) {
	which := label / 64
	pos := label % 64
	mask := uint64(1) << pos

	mine := l[which]
	found = (mine & mask) != 0

	return
}

func (l *labels) set(label byte) {
	which := label / 64
	pos := label % 64
	mask := uint64(1) << pos

	l[which] = l[which] | mask
}

func (l *labels) unset(label byte) {
	which := label / 64
	pos := label % 64
	mask := uint64(1) << pos

	l[which] = l[which] & ^mask
}

func (l *labels) clear() {
	*l = labels{}
}

func (l *labels) count() int {
	ret := bits.OnesCount64(l[0])
	ret += bits.OnesCount64(l[1])
	ret += bits.OnesCount64(l[2])
	ret += bits.OnesCount64(l[3])
	return ret
}

func (l *labels) asBytes() []byte {
	ret := make([]byte, 0, l.count())
	// this is naive, but asBytes is just a debugging method so whatever.
	for i := range byte(255) {
		if l.check(i) {
			ret = append(ret, i)
		}
	}
	return ret
}
