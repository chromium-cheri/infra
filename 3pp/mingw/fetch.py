#!/usr/bin/env python3
# Copyright 2021 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os


def do_latest():
  print('11.2.0-7')


pkgs = [
    # These were found following the dependency chain in
    # https://packages.msys2.org/package/mingw-w64-x86_64-gcc?repo=mingw64.
    # Similarly, these could be found by running pacman -S mingw-w64-x86_64-gcc
    # and reading the list of packages being installed.
    {
        'url':
            "https://mirror.msys2.org/mingw/mingw64/mingw-w64-x86_64-binutils-2.42-2-any.pkg.tar.zst",
        'name':
            "binutils-2.42-2-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-crt-git-12.0.0.r1.gdc42231f0-1-any.pkg.tar.zst",
        'name':
            "crt-git-9.0.0.6373.5be8fcd83-1-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-gcc-14.1.0-3-any.pkg.tar.zst",
        'name':
            "gcc-14.1.0-3-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-gcc-libs-14.1.0-3-any.pkg.tar.zst",
        'name':
            "gcc-libs-14.1.0-3-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-gmp-6.3.0-2-any.pkg.tar.zst",
        'name':
            "mingw-w64-x86_64-gmp-6.3.0-2-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-headers-git-12.0.0.r1.gdc42231f0-1-any.pkg.tar.zst",
        'name':
            "headers-git-12.0.0.r1.gdc42231f0-1-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-isl-0.26-1-any.pkg.tar.zst",
        'name':
            "isl-0.26-1-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-libwinpthread-git-9.0.0.6373.5be8fcd83-1-any.pkg.tar.zst",
        'name':
            "libwinpthread-git-9.0.0.6373.5be8fcd83-1-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-libiconv-1.16-2-any.pkg.tar.zst",
        'name':
            "libiconv-1.16-2-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-mpc-1.3.1-2-any.pkg.tar.zst",
        'name':
            "mpc-1.3.1-2-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-mpfr-4.2.1-2-any.pkg.tar.zst",
        'name':
            "mpfr-4.2.1-2-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-zlib-1.3.1-1-any.pkg.tar.zst",
        'name':
            "zlib-1.3.1-1-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-zstd-1.5.6-2-any.pkg.tar.zst",
        'name':
            "zstd-1.5.6-2-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-windows-default-manifest-6.4-4-any.pkg.tar.zst",
        'name':
            "windows-default-manifest-6.4-4-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-winpthreads-git-12.0.0.r1.gdc42231f0-1-any.pkg.tar.zst",
        'name':
            "winpthreads-git-12.0.0.r1.gdc42231f0-1-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-make-4.4.1-2-any.pkg.tar.zst",
        'name':
            "make-4.4.1-2-any.pkg.tar.zst",
    },
    {
        'url':
            "https://repo.msys2.org/mingw/mingw64/mingw-w64-x86_64-gettext-runtime-0.22.5-2-any.pkg.tar.zst",
        'name':
            "gettext-runtime-0.22.5-2-any.pkg.tar.zst",
    },
]


def get_download_url():
  urls = [p['url'] for p in pkgs]
  names = [p['name'] for p in pkgs]

  partial_manifest = {
      'url': urls,
      'name': names,
      'ext': '.tar.zst',
  }
  print(json.dumps(partial_manifest))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers(dest='action', required=True)

  latest = sub.add_parser("latest")
  latest.set_defaults(func=lambda _opts: do_latest())

  download = sub.add_parser("get_url")
  download.set_defaults(func=lambda _opts: get_download_url())

  opts = ap.parse_args()
  opts.func(opts)


if __name__ == '__main__':
  main()
