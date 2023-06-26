// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package scandeps

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"infra/build/siso/hashfs"
)

func TestScanDeps(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	for fname, content := range map[string]string{
		"base/base.h": `
#include <atomic>

#include "base/extra.h"
#include "base/allocator/allocator_extension.h"
`,
		"base/extra.h": `
#include <map>
#include <string>

#include "base/base_export.h"
`,
		"base/base_export.h": `
`,
		"base/allocator/allocator_extension.h": `
#include "base/base_export.h"
`,
		"apps/apps.h": `
#include <string>
#include "base/base.h"
`,
		"apps/apps.cc": `
#include <unistd.h>

#include <string>
#include "apps/apps.h"
#include "glog/logging.h"
`,
		"third_party/glog/src/glog/logging.h": `
#include <string>
#include <vector>
#include "glog/export.h"
`,
		"third_party/glog/src/glog/export.h": `
`,
		"build/third_party/libc++/trunk/include/__config": "",
		"build/third_party/libc++/trunk/include/atomic":   "",
		"build/third_party/libc++/trunk/include/string":   "",
		"build/third_party/libc++/trunk/include/vector":   "",
		"build/third_party/libc++/trunk/__config_site":    "",
	} {
		fname := filepath.Join(dir, fname)
		err := os.MkdirAll(filepath.Dir(fname), 0755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(fname, []byte(content), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}

	inputDeps := map[string][]string{
		"build/linux/debian_bullseye_amd64-sysroot:headers": {
			"build/linux/debian_bullseye_amd64-sysroot/usr/include/unistd.h",
		},
		"build/third_party/libc++/trunk/include:headers": {
			"build/third_party/libc++/trunk/include/__config",
			"build/third_party/libc++/trunk/include/atomic",
			"build/third_party/libc++/trunk/include/string",
			"build/third_party/libc++/trunk/include/vector",
		},
		"build/third_party/libc++:headers": {
			"build/third_party/libc++/trunk/__config_site",
			"build/third_party/libc++/trunk/include:headers",
		},
	}

	hashFS, err := hashfs.New(ctx, hashfs.Option{})
	if err != nil {
		t.Fatal(err)
	}
	scanDeps := New(hashFS, inputDeps)

	req := Request{
		Sources: []string{
			"apps/apps.cc",
		},
		Dirs: []string{
			"",
			"third_party/glog/src",
			"build/third_party/libc++",
			"build/third_party/libc++/trunk/include",
		},
		Sysroots: []string{
			"build/linux/debian_bullseye_amd64-sysroot",
		},
	}

	got, err := scanDeps.Scan(ctx, dir, req)
	if err != nil {
		t.Errorf("scandeps()=%v, %v; want nil err", got, err)
	}

	want := []string{
		"apps",
		"apps/apps.cc",
		"apps/apps.h",
		"base",
		"base/allocator",
		"base/allocator/allocator_extension.h",
		"base/base.h",
		"base/base_export.h",
		"base/extra.h",
		"third_party/glog/src",
		"third_party/glog/src/glog",
		"third_party/glog/src/glog/export.h",
		"third_party/glog/src/glog/logging.h",
	}
	if diff := cmp.Diff(want, got, cmpopts.SortSlices(func(a, b string) bool { return a < b })); diff != "" {
		t.Errorf("scandeps diff -want +got:\n%s", diff)
	}
}

func TestScanDeps_SelfIncludeInComment(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	for fname, content := range map[string]string{
		"third_party/vulkan-deps/vulkan-validation-layers/src/layers/external/vma/vk_mem_alloc.h": `

#ifndef AMD_VULKAN_MEMORY_ALLOCATOR_H
#define AMD_VULKAN_MEMORY_ALLOCATOR_H

/*
Define this macro to include custom header files without having to edit this fil
e directly, e.g.:

    // Inside of "my_vma_configuration_user_includes.h":

    #include "my_custom_assert.h" // for MY_CUSTOM_ASSERT
    #include "my_custom_min.h" // for my_custom_min
    #include <algorithm>
    #include <mutex>

    // Inside a different file, which includes "vk_mem_alloc.h":

    #define VMA_CONFIGURATION_USER_INCLUDES_H "my_vma_configuration_user_includes.h"
    #define VMA_ASSERT(expr) MY_CUSTOM_ASSERT(expr)
    #define VMA_MIN(v1, v2)  (my_custom_min(v1, v2))
    #include "vk_mem_alloc.h"
    ...

The following headers are used in this CONFIGURATION section only, so feel free to
remove them if not needed.
*/
#if !defined(VMA_CONFIGURATION_USER_INCLUDES_H)
    #include <cassert> // for assert
    #include <algorithm> // for min, max
    #include <mutex>
#else
    #include VMA_CONFIGURATION_USER_INCLUDES_H
#endif

#endif
`,
		"third_party/vulkan-deps/vulkan-validation-layers/src/layers/external/vma/vma.h": `
#pragma once
#include "vma/vk_mem_alloc.h"
`,
		"apps/apps.cc": `
#include "vma/vma.h"
`,
	} {
		fname := filepath.Join(dir, fname)
		err := os.MkdirAll(filepath.Dir(fname), 0755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(fname, []byte(content), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}
	inputDeps := map[string][]string{}

	hashFS, err := hashfs.New(ctx, hashfs.Option{})
	if err != nil {
		t.Fatal(err)
	}
	scanDeps := New(hashFS, inputDeps)

	req := Request{
		Sources: []string{
			"apps/apps.cc",
		},
		Dirs: []string{
			"",
			"third_party/vulkan-deps/vulkan-validation-layers/src/layers/external",
		},
	}
	got, err := scanDeps.Scan(ctx, dir, req)
	if err != nil {
		t.Errorf("scandeps()=%v, %v; want nil err", got, err)
	}

	want := []string{
		"apps",
		"apps/apps.cc",
		"third_party/vulkan-deps/vulkan-validation-layers/src/layers/external",
		"third_party/vulkan-deps/vulkan-validation-layers/src/layers/external/vma",
		"third_party/vulkan-deps/vulkan-validation-layers/src/layers/external/vma/vk_mem_alloc.h",
		"third_party/vulkan-deps/vulkan-validation-layers/src/layers/external/vma/vma.h",
	}
	if diff := cmp.Diff(want, got, cmpopts.SortSlices(func(a, b string) bool { return a < b })); diff != "" {
		t.Errorf("scandeps diff -want +got:\n%s", diff)
	}
}

func TestScanDeps_IncludeByDifferentMacroValue(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()

	for fname, content := range map[string]string{
		"third_party/harfbuzz-ng/src/src/hb-subset.cc": `
#include "hb-ot-post-table.hh"
#include "hb-ot-cff1-table.hh"
`,
		"third_party/harfbuzz-ng/src/src/hb-ot-post-table.hh": `
#ifndef HB_OT_POST_TABLE_HH
#define HB_OT_POST_TABLE_HH

#define HB_STRING_ARRAY_NAME format1_names
#define HB_STRING_ARRAY_LIST "hb-ot-post-macroman.hh"
#include "hb-string-array.hh"
#undef HB_STRING_ARRAY_LIST
#undef HB_STRING_ARRAY_NAME

#endif
`,
		"third_party/harfbuzz-ng/src/src/hb-ot-cff1-table.hh": `
#ifndef HB_OT_CFF1_TABLE_HH
#define HB_OT_CFF1_TABLE_HH

#define HB_STRING_ARRAY_NAME cff1_std_strings
#define HB_STRING_ARRAY_LIST "hb-ot-cff1-std-str.hh"
#include "hb-string-array.hh"
#undef HB_STRING_ARRAY_LIST
#undef HB_STRING_ARRAY_NAME

#endif
`,
		"third_party/harfbuzz-ng/src/src/hb-string-array.hh": `
#ifndef HB_STRING_ARRAY_HH
#if 0 /* Make checks happy. */
#define HB_STRING_ARRAY_HH
#endif

static const union HB_STRING_ARRAY_TYPE_NAME {
  struct {
/* I like to avoid storing the nul-termination byte since we don't need it,
 * but C++ does not allow that.
 * https://stackoverflow.com/q/28433862
 */
#define _S(s) char HB_PASTE (str, __LINE__)[sizeof (s)];
#include HB_STRING_ARRAY_LIST
#undef _S
  } st;
  char str[HB_VAR_ARRAY];
}
HB_STRING_ARRAY_POOL_NAME =
{
  {
#define _S(s) s,
#include HB_STRING_ARRAY_LIST
#undef _S
  }
};
static const unsigned int HB_STRING_ARRAY_OFFS_NAME[] =
{
#define _S(s) offsetof (union HB_STRING_ARRAY_TYPE_NAME, st.HB_PASTE(str, __LINE__)),
#include HB_STRING_ARRAY_LIST
#undef _S
  sizeof (HB_STRING_ARRAY_TYPE_NAME)
};

#endif
`,
		"third_party/harfbuzz-ng/src/src/hb-ot-post-macroman.hh": `
#ifndef HB_OT_POST_MACROMAN_HH
#if 0 /* Make checks happy. */
#define HB_OT_POST_MACROMAN_HH
#include "hb.hh"
#endif

_S(".notdef")
#endif
`,
		"third_party/harfbuzz-ng/src/src/hb-ot-cff1-std-str.hh": `
#ifndef HB_OT_CFF1_STD_STR_HH
#if 0 /* Make checks happy. */
#define HB_OT_CFF1_STD_STR_HH
#include "hb.hh"
#endif

_S(".notdef")
#endif
`,
	} {
		fname := filepath.Join(dir, fname)
		err := os.MkdirAll(filepath.Dir(fname), 0755)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(fname, []byte(content), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}

	inputDeps := map[string][]string{}
	hashFS, err := hashfs.New(ctx, hashfs.Option{})
	if err != nil {
		t.Fatal(err)
	}
	scanDeps := New(hashFS, inputDeps)

	req := Request{
		Sources: []string{
			"third_party/harfbuzz-ng/src/src/hb-subset.cc",
		},
		Dirs: []string{
			"",
			"third_party/harfbuzz-ng/src/src",
		},
	}
	got, err := scanDeps.Scan(ctx, dir, req)
	if err != nil {
		t.Errorf("scandeps()=%v, %v; want nil err", got, err)
	}

	want := []string{
		"third_party/harfbuzz-ng/src/src",
		"third_party/harfbuzz-ng/src/src/hb-subset.cc",
		"third_party/harfbuzz-ng/src/src/hb-ot-post-table.hh",
		"third_party/harfbuzz-ng/src/src/hb-ot-cff1-table.hh",
		"third_party/harfbuzz-ng/src/src/hb-string-array.hh",
		"third_party/harfbuzz-ng/src/src/hb-ot-post-macroman.hh",
		"third_party/harfbuzz-ng/src/src/hb-ot-cff1-std-str.hh",
	}
	if diff := cmp.Diff(want, got, cmpopts.SortSlices(func(a, b string) bool { return a < b })); diff != "" {
		t.Errorf("scandeps diff -want +got:\n%s", diff)
	}
}
