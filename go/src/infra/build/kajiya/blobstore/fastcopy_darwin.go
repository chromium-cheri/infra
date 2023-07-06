// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build darwin

package blobstore

/*
#include <stdint.h> // for uint32_t
#include <stdlib.h> // for free
#include <sys/clonefile.h>
*/
import "C"

import (
	"syscall"
	"unsafe"
)

// https://github.com/apple/darwin-xnu/blob/2ff845c2e033bd0ff64b5b6aa6063a1f8f65aa32/bsd/sys/clonefile.h#L33
const cloneNoFollow int32 = 0x0001

// fastCopy copies a file from source to destination using a clonefile syscall.
// This is nicer than using a hard link, because it means that even if the file
// is accidentally modified, the copy will still have the original contents.
func fastCopy(source, destination string) error {
	src, dest := C.CString(source), C.CString(destination)
	defer C.free(unsafe.Pointer(src))
	defer C.free(unsafe.Pointer(dest))

	ret, err := C.clonefile(src, dest, C.uint32_t(cloneNoFollow))
	if ret == -1 {
		return err.(syscall.Errno)
	}
	return nil
}
