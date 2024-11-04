// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package pbstore

import (
	"errors"
)

var (
	ErrRequiresTransaction = errors.New("requires open datastore transaction")
	ErrAlreadyExists       = errors.New("message already exists so cannot be created")
)

const RPCErrorIndex = -1

// IndexedError is a mapping of message index to a corresponding error.
//
// The index RPCErrorIndex indicates some error which affects the entire batch.
//
// Note that it is safe to index into a nil IndexedError - it will return nil
// errors.
//
// When this library returns an IndexedError containing no errors, it will
// ALWAYS return nil. This allows expected usage of:
//
//	err := SomeOperation(...)
//	if err != nil {
//	  return err.AsError()
//	}
//
// And
//
//	var ids []int
//	msgs, err := SomeOperation(..., ids)
//	for i, msgs := range msgs {
//	  if err[i] != nil {
//	    // handle
//	  }
//	  ...
//	}
type IndexedError map[int]error

// AsError converts this IndexedError to an `error` interface.
//
// IndexedError does not directly implement the `error` interface to avoid
// problems where IndexedError(nil) is slotted into an `error` interface,
// leading to confusing behavior (because this `error` does not == nil).
//
// If the IndexedError contains only one error, only that error is returned.
func (i IndexedError) AsError() error {
	slc := i.Unwrap()
	switch len(slc) {
	case 0:
		return nil
	case 1:
		return slc[0]
	}
	return errors.Join(slc...)
}

// Unwrap returns a flattened view of errors in this IndexedError.
//
// If this IndexedError returns an RPCError, it is returned as the sole error.
func (i IndexedError) Unwrap() []error {
	if i == nil {
		return nil
	}

	if rpcErr, ok := i[RPCErrorIndex]; ok {
		return []error{rpcErr}
	}

	ret := make([]error, 0, len(i))
	for _, err := range i {
		ret = append(ret, err)
	}
	return ret
}

func (i *IndexedError) Set(idx int, err error) bool {
	if err == nil {
		return false
	}
	if *i == nil {
		*i = make(IndexedError)
	}
	(*i)[idx] = err
	return true
}

func (i *IndexedError) SetRPCErr(err error) bool {
	return i.Set(RPCErrorIndex, err)
}

func (i *IndexedError) Clear(idx int) {
	if *i == nil {
		return
	}
	delete(*i, idx)
	if len(*i) == 0 {
		*i = nil
	}
}

func (i *IndexedError) Filter(target error) {
	if *i == nil {
		return
	}
	for idx, err := range *i {
		if errors.Is(err, target) {
			delete(*i, idx)
		}
	}
	if len(*i) == 0 {
		*i = nil
	}
}
