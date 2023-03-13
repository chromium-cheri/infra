#!/bin/bash
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

apr_version="1.7.2"
apr_iconv_version="1.2.2"
apr_util_version="1.5.4"
httpd_version="2.4.55"
pcre_version="8.45"
php_version="7.3.31"

build="$PWD/build"
src="$PWD/src"

mkdir "${build}"
mkdir "${src}"

cd "${src}"

# move internal link to end of path
PATH=$(echo $PATH | sed 's/:\/usr\/bin//g'):/usr/bin

echo "Setup file directories for httpd, apr, apr-iconv, apr-util, pcre"
tar xf "../httpd-${httpd_version}.tar.gz"
mv -v "httpd-${httpd_version}" httpd

tar xf "../apr-${apr_version}.tar.gz"
mv -v "apr-${apr_version}" ./httpd/srclib/apr

tar xf "../apr-iconv-${apr_iconv_version}.tar.gz"
mv -v "apr-iconv-${apr_iconv_version}" ./httpd/srclib/apr-iconv

tar xf "../apr-util-${apr_util_version}.tar.gz"
mv -v "apr-util-${apr_util_version}" ./httpd/srclib/apr-util

tar xf "../pcre-${pcre_version}.tar.gz"
mv -v "pcre-${pcre_version}" ./httpd/srclib/pcre

# remove old windows compiler
sed -i '/#define _WIN32_WINNT 0x0501/d' ./httpd/srclib/apr/include/apr.hw

echo "Build PCRE library"

cd httpd/srclib/pcre

cmake -G "NMake Makefiles"\
    -DCMAKE_BUILD_TYPE=RelWithDebInfo \
    -DBUILD_SHARED_LIBS=ON \
    -DPCRE_BUILD_PCRECPP=OFF \
    -DPCRE_BUILD_PCREGREP=OFF \
    -DPCRE_SUPPORT_UTF=ON \
    -DPCRE_SUPPORT_JIT=ON -DPCRE_SUPPORT_BSR_ANYCRLF=ON \
    -DPCRE_SUPPORT_UNICODE_PROPERTIES=ON \
    -DPCRE_REBUILD_CHARTABLES=ON

nmake

cd ../../..

echo "Build httpd"
cd httpd
if [ $_3PP_PLATFORM == "windows-amd64" ]; 
then 
    set CL=/D_WIN32_WINNT#0x0600 /D "WIN64" /D "_WIN64"
    set _LINK_=/MANIFEST /MACHINE:x64
fi
nmake -f Makefile.win _buildr