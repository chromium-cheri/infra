// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package scandeps provides forged C/C++ dependency scanner.
// Compared with Goma's input processor, it only supports simple
// form of C preprocessor directives and uses precomputed subtree
// for sysroots or complicated include dirs.
//
// It only checks the following forms of #include
//
//	#include "foo.h"
//	#include <foo.h>
//	#include FOO_H
//
// to support last case, it also checks the following forms of #define
//
//	#define FOO_H "foo.h"
//	#define FOO_H <foo.h>
//	#define FOO_H OTHER_FOO_H
//
// Since it doesn't process `#if` or `#ifdef`, it expands all possible
// values of macros for `#include FOO_H`.
//
// It doesn't allow comments nor multiline (\ at the end of line)
// for the directives.
//
// Also it uses input_deps's label for sysroots etc.
// if include dir or sysroot dir has label with `:headers`,
// it adds files of the input_deps instead of scanning files
// in the dir.
package scandeps
