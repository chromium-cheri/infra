package main

import (
	"testing"
)

func TestSet(t *testing.T) {
	cs := NewSet(0)

	add := cs.Add("hello")
	if !add {
		t.Errorf("Add got %t, expected %t", add, true)
	}

	add = cs.Add("hello")
	if add {
		t.Errorf("Add got %t, expected %t", add, false)
	}

	add = cs.Add("bye")
	if !add {
		t.Errorf("Add got %t, expected %t", add, false)
	}
}

func TestMap(t *testing.T) {
	m := NewFileHashMap()

	hash, ok := m.Filehash("nonexistent")
	if hash != "" {
		t.Errorf("Filehash got hash %s, expected %s", hash, "")
	}
	if ok {
		t.Errorf("Filehash got %t, expected %t", ok, false)
	}

	fname, ok := m.Filename("nonexistent")
	if fname != "" {
		t.Errorf("Filename got filename %s, expected %s", fname, "")
	}
	if ok {
		t.Errorf("Filename got %t, expected %t", ok, false)
	}

	add := m.Add("hello", "hash")
	if !add {
		t.Errorf("Add got %t, expected %t", add, true)
	}

	add = m.Add("bye", "hash")
	if add {
		t.Errorf("Add got %t, expected %t", add, false)
	}

	hash, ok = m.Filehash("hello")
	if hash != "hash" {
		t.Errorf("Filehash got hash %s, expected %s", hash, "hashhello")
	}
	if !ok {
		t.Errorf("Filehash got %t, expected %t", ok, true)
	}

	fname, ok = m.Filename("hash")
	if fname != "hello" {
		t.Errorf("Filename got filename %s, expected %s", fname, "hello")
	}
	if !ok {
		t.Errorf("Filename got %t, expected %t", ok, true)
	}
}
