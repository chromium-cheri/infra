#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os

apr_version = "1.7.2"
apr_iconv_version = "1.2.2"
apr_util_version = "1.5.4"
httpd_version = "2.4.55"
openssl_version="1.1.1j"
pcre_version = "8.45"
php_version = "7.3.31"
zlib_version="1.2.13"


def do_latest():
  print('httpd{0}.php{1}.chromium.5'.format(httpd_version, php_version))


def get_download_url():
  urls = [
      "https://archive.apache.org/dist/apr/"
      "apr-{}.tar.gz".format(apr_version),
      "https://archive.apache.org/dist/apr/"
      "apr-util-{}.tar.gz".format(apr_util_version),
      "https://archive.apache.org/dist/apr/"
      "apr-iconv-{}.tar.gz".format(apr_iconv_version),
      "https://archive.apache.org/dist/httpd/"
      "httpd-{}.tar.gz".format(httpd_version),
      "https://www.openssl.org/source/"
      "openssl-{}.tar.gz".format(openssl_version),
      "https://sourceforge.net/projects/pcre/files/pcre/"
      "{0}/pcre-{0}.tar.gz/download".format(pcre_version),
      "https://secure.php.net/distributions/"
      "php-{}.tar.gz".format(php_version),
      "https://github.com/brechtsanders/winlibs_mingw/releases/download/12.2.0-15.0.7-10.0.0-ucrt-r4/winlibs-x86_64-posix-seh-gcc-12.2.0-mingw-w64ucrt-10.0.0-r4.zip",
      "https://sourceforge.net/projects/gnuwin32/files/gawk/3.1.6-1/gawk-3.1.6-1-bin.zip/download",
      "https://github.com/madler/zlib/archive/refs/tags/v{}.tar.gz".format(zlib_version),
      "https://ftp.gnu.org/pub/gnu/libiconv/libiconv-1.17.tar.gz",
      "https://ftp.gnu.org/gnu/bison/bison-3.0.1.tar.gz",
      "https://sourceforge.net/projects/winflexbison/files/win_flex_bison3-latest.zip/download",
      "https://sourceforge.net/projects/gnuwin32/files//sed/4.2.1/sed-4.2.1-bin.zip/download",
      "https://github.com/skvadrik/re2c/archive/refs/tags/3.0.zip"
  ]

  packages = [
      "apr-{}.tar.gz".format(apr_version),
      "apr-util-{}.tar.gz".format(apr_util_version),
      "apr-iconv-{}.tar.gz".format(apr_iconv_version),
      "httpd-{}.tar.gz".format(httpd_version),
      "openssl-{}.tar.gz".format(openssl_version),
      "pcre-{}.tar.gz".format(pcre_version),
      "php-{}.tar.gz".format(php_version),
      "winlibs-x86_64-posix-seh-gcc-12.2.0-mingw-w64ucrt-10.0.0-r4.zip",
      "gawk-3.1.6-1-bin.zip",
      "zlib-{}.tar.gz".format(zlib_version),
      "libiconv-1.17.tar.gz",
      "bison-3.0.1.tar.gz",
      "win_flex_bison3-latest.zip",
      "sed-4.2.1-bin.zip",
      "re2c-3.0.zip"
  ]

  partial_manifest = {
      'url': urls,
      'name': packages,
      'ext': '.tar.gz',
  }
  print(json.dumps(partial_manifest))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers()

  latest = sub.add_parser("latest")
  latest.set_defaults(func=lambda _opts: do_latest())

  download = sub.add_parser("get_url")
  download.set_defaults(func=lambda _opts: get_download_url())

  opts = ap.parse_args()
  opts.func(opts)


if __name__ == '__main__':
  main()
