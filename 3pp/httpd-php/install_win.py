#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import json
import tarfile
import subprocess
import sys


def nmake_windows_builder():
  init_directory = os.getcwd()
  os.chdir("./httpd")

  # nmake /f Makefile.win _buildr
  # set CL=/D_WIN32_WINNT#0x0600 /D "WIN64" /D "_WIN64"
  # set _LINK_=/MANIFEST /MACHINE:x64
  if os.environ.get("_3PP_PLATFORM") == "windows-amd64":
    os.environ["CL"] = "/D_WIN32_WINNT#0x0600 /D \"WIN64\" /D \"_WIN64\""
    os.environ["_LINK_"] = "/MANIFEST /MACHINE:x64"
    print("setting x64 settings")
  # elif os.environ.get("_3PP_PLATFORM") == "windows-arm64":
  #   os.environ["CL"] = "/D_WIN32_WINNT#0x0600 /D \"WIN64\" /D \"_WIN64\"  /D \"ARM64\""
  #   os.environ["_LINK_"] = "/MANIFEST /MACHINE:arm64"
  res = subprocess.run(["nmake", "-f", "Makefile.win", "_buildr"])
  print("exit process for nmake is %d" % res.returncode)
  if (res.returncode != 0):
    print("nmake -f Makefile.win _buildr failed")
    return sys.exit(res.returncode)

  os.chdir(init_directory)


def cmake_pcre():
  init_directory = os.getcwd()
  os.chdir("./httpd/srclib/pcre")

  cmd = []
  cmd.append("cmake")
  cmd.append("-G")
  cmd.append("NMake Makefiles")
  cmd.append("-DCMAKE_BUILD_TYPE=RelWithDebInfo")
  cmd.append("-DBUILD_SHARED_LIBS=ON")
  cmd.append("-DPCRE_BUILD_PCRECPP=OFF")
  cmd.append("-DPCRE_BUILD_PCREGREP=OFF")
  cmd.append("-DPCRE_SUPPORT_UTF=ON")
  cmd.append("-DPCRE_SUPPORT_JIT=ON")
  cmd.append("-DPCRE_SUPPORT_BSR_ANYCRLF=ON")
  cmd.append("-DPCRE_SUPPORT_UNICODE_PROPERTIES=ON")
  # cmd.append("-DPCRE_REBUILD_CHARTABLES=ON")

  res = subprocess.run(cmd)

  if (res.returncode != 0):
    print("cmake -G NMake Makefiles failed")
    sys.exit(0)

  res = subprocess.run(["nmake"])
  # devenv PCRE.sln /build "Release|x64" /project pcre
  # res = subprocess.run(["devenv", "PCRE.sln", "/build", "Release|win32", "/project", "pcre"])

  if (res.returncode != 0):
    print("nmake inside pcre failed")
    return sys.exit(res.returncode)

  os.chdir(init_directory)


def delete_old_windows_compiler():
  with open("./httpd/srclib/apr/include/apr.hw", "r") as f:
    lines = f.readlines()
  with open("./httpd/srclib/apr/include/apr.hw", "w") as f:
    for line in lines:
      if line.strip("\n") != "#define _WIN32_WINNT 0x0501":
        f.write(line)

def build_ssl():
  init_directory = os.getcwd()
  os.chdir("./httpd/srclib/pcre")

# perl Configure no-comp VC-WIN64A
# rem Win32Build
# rem perl Configure no-comp VC-WIN32
# nmake -f makefile
  res = subprocess.run(["perl", "Configure", "no-comp", "VC-WIN64A"])

  if (res.returncode != 0):
    print("perl -G openssl failed")
    sys.exit(0)

  res = subprocess.run(["nmake", "-f", "makefile"])

  if (res.returncode != 0):
    print("nmake -f makefile inside openssl")
    sys.exit(0)



  os.chdir(init_directory)

def unzip_tar_file(tar_file, old_name, clean_name, location):
  file = tarfile.open(tar_file)
  file.extractall(location)
  file.close()
  os.rename(
      os.path.join(location, old_name), os.path.join(location, clean_name))


def unzip_tar_files():
  unzip_tar_file("../httpd-2.4.55.tar.gz", "httpd-2.4.55", "httpd", ".")
  unzip_tar_file("../apr-1.7.2.tar.gz", "apr-1.7.2", "apr", "./httpd/srclib")
  unzip_tar_file("../apr-iconv-1.2.2.tar.gz", "apr-iconv-1.2.2", "apr-iconv",
                 "./httpd/srclib")
  unzip_tar_file("../apr-util-1.5.4.tar.gz", "apr-util-1.5.4", "apr-util",
                 "./httpd/srclib")
  unzip_tar_file("../pcre-8.45.tar.gz", "pcre-8.45", "pcre", "./httpd/srclib")
  unzip_tar_file("../openssl-1.1.1j.tar.gz", "openssl-1.1.1j", "openssl", "./httpd/srclib")

def main():
  

  os.mkdir("./src")
  os.chdir("./src")

  unzip_tar_files()

  delete_old_windows_compiler()

  cmake_pcre()

  build_ssl()

  nmake_windows_builder()


if __name__ == '__main__':
  main()
