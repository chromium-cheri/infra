package protoradix

import (
	"testing"

	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestLabels(t *testing.T) {
	l := labels{}

	l.set(17)
	assert.That(t, l.count(), should.Equal(1))
	assert.That(t, l.asBytes(), should.Match([]byte{17}))

	idx, found := l.find(17)
	assert.That(t, found, should.BeTrue)
	assert.That(t, idx, should.Equal(0))

	idx, found = l.find(18)
	assert.That(t, found, should.BeFalse)
	assert.That(t, idx, should.Equal(1))

	idx, found = l.find(15)
	assert.That(t, found, should.BeFalse)
	assert.That(t, idx, should.Equal(0))

	l.set(178)
	assert.That(t, l.count(), should.Equal(2))
	assert.That(t, l.asBytes(), should.Match([]byte{17, 178}))

	idx, found = l.find(17)
	assert.That(t, found, should.BeTrue)
	assert.That(t, idx, should.Equal(0))

	idx, found = l.find(18)
	assert.That(t, found, should.BeFalse)
	assert.That(t, idx, should.Equal(1))

	idx, found = l.find(15)
	assert.That(t, found, should.BeFalse)
	assert.That(t, idx, should.Equal(0))

	idx, found = l.find(177)
	assert.That(t, found, should.BeFalse)
	assert.That(t, idx, should.Equal(1))

	idx, found = l.find(178)
	assert.That(t, found, should.BeTrue)
	assert.That(t, idx, should.Equal(1))

	idx, found = l.find(254)
	assert.That(t, found, should.BeFalse)
	assert.That(t, idx, should.Equal(2))

	l.unset(17)
	assert.That(t, l.count(), should.Equal(1))
	assert.That(t, l.asBytes(), should.Match([]byte{178}))

	idx, found = l.find(254)
	assert.That(t, found, should.BeFalse)
	assert.That(t, idx, should.Equal(1))
}
