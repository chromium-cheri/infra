#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import json
import tarfile
import shutil
import subprocess
import sys
import zipfile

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
  elif os.environ.get("_3PP_PLATFORM") == "windows-arm64":
    # export CL=/D_WIN32_WINNT#0x0600 /D \"WIN64\" /D \"_WIN64\""
    # export _LINK=/MANIFEST /MACHINE:arm64
    print("using arm architecture")
    os.environ["CL"] = "/D_WIN32_WINNT=0x0A600 /D \"ARM64\" /D \"_ARM64_\""
    os.environ["_LINK_"] = "/MANIFEST /MACHINE:arm64"
  res = subprocess.run(["nmake", "-f", "Makefile.win", "_buildr", "CPU=ARM64"])
  print("exit process for nmake is %d" % res.returncode)
  if (res.returncode != 0):
    print("nmake -f Makefile.win _buildr failed")
    os.chdir("./srclib/apr/tools")
    # gcc gen_test_char.c -I"(where ever apr is)/apr/include" -o gen_test_char
    # res = subprocess.run(["gcc", "gen_test_char.c", "-I", "./apr.include", "-o", "gen_test_char"])
    # gcc -Wall -O2 -DCROSS_COMPILE gen_test_char.c -s -o gen_test_char
    res = os.system("gcc -Wall -O2 -DCROSS_COMPILE gen_test_char.c -s -o gen_test_char")
    print("gcc res = ", res)

    os.chdir("..")
    os.remove("./LibR/gen_test_char.exe")
    os.rename("./tools/gen_test_char.exe", "./LibR/gen_test_char.exe")

    # arm-64 might need a retry
    os.chdir(init_directory)
    os.chdir("./httpd")


    print("retry - gcc failure for arm64")
    os.remove("./srclib/apr/include/apr_escape_test_char.h")
    os.system(".\\srclib\\apr\\LibR\\gen_test_char.exe > .\\srclib\\apr\\include\\apr_escape_test_char.h")


    res = subprocess.run(["nmake", "-f", "Makefile.win", "_buildr", "CPU=ARM64"])

    if res.returncode != 0:
      print("second gcc failure for gen_test_char")

      os.chdir("./server")
      os.remove("./gen_test_char.exe")
      res = os.system("gcc -Wall -O2 -DCROSS_COMPILE gen_test_char.c -s -o gen_test_char")
      print("gcc 2 res  = ", res)
      os.system("gen_test_char.exe > test_char.h")

      os.chdir(init_directory)
      os.chdir("./httpd")
      res = subprocess.run(["nmake", "-f", "Makefile.win", "_buildr", "CPU=ARM64"])

      if res.returncode != 0:
        print("gcc failed")
        return sys.exit(res.returncode)
      else:
        print("completed compiling windows")
        os.chdir(init_directory)
        return 0
    else:
      os.chdir(init_directory)
      print("completed compiling windows")
      return sys.exit(res.returncode)

  os.chdir(init_directory)

def build_openssl():
  init_directory = os.getcwd()
  os.chdir("./httpd/srclib/openssl")

  #   :openssl
  # REM === OpenSSL ===
  # rem https://github.com/openssl/openssl.git
  # cd /d "%OPENSSL_DIR%"
  # git clean -xfd
  # git checkout tags/OpenSSL_1_1_1l
  # rem Win64Build
  # perl Configure no-comp VC-WIN64A
  # rem Win32Build
  # rem perl Configure no-comp VC-WIN32
  # nmake -f makefile VC-WIN64-ARM
  res = 1

  if os.environ.get("_3PP_PLATFORM") == "windows-amd64":
    res = subprocess.run(["perl.bat", "Configure", "no-comp", "VC-WIN64A"])
  elif os.environ.get("_3PP_PLATFORM") == "windows-arm64":
    res = subprocess.run(["perl.bat", "Configure", "no-comp", "VC-WIN64-ARM"])
  else:
    res = subprocess.run(["perl.bat", "Configure", "no-comp", "VC-WIN32"])
  if (res.returncode != 0):
    print("open ssl perl failed")
    return sys.exit(res.returncode)
  
  res = subprocess.run(["nmake", "-f", "makefile"])

  if (res.returncode != 0):
    print("open ssl nmake failed")
    return sys.exit(res.returncode)

  os.chdir(init_directory)

def enable_openssl_apr():
  with open("./httpd/srclib/apr-util/include/apu.hw", "r") as f:
    lines = f.readlines()
  with open("./httpd/srclib/apr-util/include/apu.hw", "w") as f:
    for line in lines:
      if "APU_HAVE_CRYPTO" in line:
        print("apu replaced crypto 0 with 1")
        f.write(line.replace("0", "1"))
      else:
        f.write(line)

def apr_uses_base_4gb():
  # 0x40000000
  # ee6b3000
  # /base:"0x6EEC0000"
  with open ("./httpd/srclib/apr/libapr.mak", "r") as f:
    lines = f.readlines()
  with open("./httpd/srclib/apr/libapr.mak", "w") as f:
    for line in lines:
      if "/base:\"0x6EEC0000\"" in line:
        print("found line base", line)
        line = line.replace("/base:\"0x6EEC0000\"", "")
      f.write(line)

def ap_iconv_remove_base():
  with open ("./httpd/srclib/apr-iconv/libapriconv.mak", "r") as f:
    lines = f.readlines()
  with open("./httpd/srclib/apr-iconv/libapriconv.mak", "w") as f:
    for line in lines:
      if "/base:\"0x6EE50000\"" in line:
        print("found line base", line)
        line = line.replace("/base:\"0x6EE50000\"", "")
      f.write(line)

def ap_util_remove_base():
  with open ("./httpd/srclib/apr-util/libaprutil.mak", "r") as f:
    lines = f.readlines()
  with open("./httpd/srclib/apr-util/libaprutil.mak", "w") as f:
    for line in lines:
      if "/base:\"0x6EE60000\"" in line:
        print("found line base", line)
        line = line.replace("/base:\"0x6EE60000\"", "")
      f.write(line)

def remove_base(file_path, base_num):
  with open (file_path, "r") as f:
    lines = f.readlines()
  with open(file_path, "w") as f:
    for line in lines:
      if f"/base:\"{base_num}\"" in line:
        print("found line base", line)
        line = line.replace(f"/base:\"{base_num}\"", "")
      f.write(line)

def remove_text(file_path, text, replace=""):
  with open (file_path, "r") as f:
    lines = f.readlines()
  with open(file_path, "w") as f:
    for line in lines:
      if text in line:
        print("found line base", line)
        line = line.replace(text, replace)
      f.write(line)

def remove_at(file_path):
  with open (file_path, "r") as f:
    lines = f.readlines()
  with open(file_path, "w") as f:
    for line in lines:
      if line.count("@") != 2:
        continue
      start = line.index("@")
      end = line.index("@", start+1)
      line = line[0:start] + line[end+1:len(line)]
      f.write(line)

def replace_line(file_path, text_in_line, replace):
  with open (file_path, "r") as f:
    lines = f.readlines()
  with open(file_path, "w") as f:
    for line in lines:
      if text_in_line in line:
        line = replace
      f.write(line)

def add_to_end_of_file(file_path, text):
  with open (file_path, "r") as f:
    lines = f.readlines()
  with open(file_path, "w") as f:
    for line in lines:
      f.write(line)
    f.write(text)

def replace_line_till(file_path, text_start, text_end):
  add = True
  with open (file_path, "r") as f:
    lines = f.readlines()
  with open(file_path, "w") as f:
    for line in lines:
      add_start = add
      if text_start in line:
        add = False
      elif text_end in line:
        add = True
      if add and add_start:
        f.write(line)

def empty_file(file):
  with open(file, "r+") as f:

    # Delete all lines from the file.
    f.truncate(0)

    # Close the file.
    f.close()

def delete_base_addr():
  with open("./httpd/srclib/apr-iconv/build/BaseAddr.ref", "r+") as f:

    # Delete all lines from the file.
    f.truncate(0)

    # Close the file.
    f.close()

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

def unzip_tar_file(tar_file, old_name, clean_name, location):
  file = tarfile.open(tar_file)
  file.extractall(location)
  file.close()
  os.rename(
      os.path.join(location, old_name), os.path.join(location, clean_name))
  
def unzip_zip_file(zip_file_name, location):
  # Open the zip file in read mode.
  with zipfile.ZipFile(zip_file_name, "r") as zip_file:

      # Extract all the files and folders from the zip file to the current directory.
      print("extracting file", zip_file_name)
      zip_file.extractall(location)
      print("finished extracting file")

  # Close the `ZipFile` object.
  zip_file.close()


def unzip_tar_files():
  unzip_tar_file("../httpd-2.4.55.tar.gz", "httpd-2.4.55", "httpd", ".")
  unzip_tar_file("../apr-1.7.2.tar.gz", "apr-1.7.2", "apr", "./httpd/srclib")
  unzip_tar_file("../apr-iconv-1.2.2.tar.gz", "apr-iconv-1.2.2", "apr-iconv",
                 "./httpd/srclib")
  unzip_tar_file("../apr-util-1.5.4.tar.gz", "apr-util-1.5.4", "apr-util",
                 "./httpd/srclib")
  unzip_tar_file("../pcre-8.45.tar.gz", "pcre-8.45", "pcre", "./httpd/srclib")
  unzip_tar_file("../openssl-1.1.1j.tar.gz", "openssl-1.1.1j", "openssl", "./httpd/srclib")
  unzip_tar_file("../zlib-1.2.13.tar.gz", "zlib-1.2.13", "zlib", "./httpd/srclib")

  unzip_zip_file("../gawk-3.1.6-1-bin.zip", "./gawk-3.1.6-1")

def save_current_to_path():
  curr_path = os.getcwd()
  os.environ["PATH"] = os.environ.get("PATH") + ";" + curr_path

def save_awk_to_path():
  init_dir = os.getcwd()
  os.chdir("./gawk-3.1.6-1/bin")
  awk_path = os.getcwd()
  os.environ["PATH"] = os.environ.get("PATH") + ";" + awk_path
  print(os.environ.get("PATH"))
  os.chdir(init_dir)


def save_mingw_to_path():
  init_dir = os.getcwd()
  os.chdir("./mingw64/bin")
  mingw_path = os.getcwd()
  os.environ["PATH"] = os.environ.get("PATH") + ";" + mingw_path
  print(os.environ.get("PATH"))
  os.chdir(init_dir)

def get_tools_prefix():
  path_text = os.environ.get("PATH")
  path_dirs = path_text.split(";")

  for path_dir in path_dirs:
    if path_dir.endswith("tools_prefix"):
      return path_dir

def add_mingw_to_path():
  tools_prefix = get_tools_prefix()
  mingw_path = tools_prefix + "\\mingw64\\bin"
  os.environ["PATH"] = os.environ.get("PATH") + ";" + mingw_path

def print_files(dir_name):
    files = os.listdir(dir_name)
    print("starting for " + dir_name)
    for file in files:
      print(file)
    print("ending for " + dir_name)

def nmake_zlib():
  print("starting zlib compilation")
  init_directory = os.getcwd()

  os.chdir("./httpd/srclib/zlib")

  if os.environ.get("_3PP_PLATFORM") == "windows-amd64":
    os.environ["CL"] = "/D_WIN32_WINNT#0x0600 /D \"WIN64\" /D \"_WIN64\""
    os.environ["_LINK_"] = "/MANIFEST /MACHINE:x64"
    print("setting x64 settings")
  elif os.environ.get("_3PP_PLATFORM") == "windows-arm64":
    # export CL=/D_WIN32_WINNT#0x0600 /D \"WIN64\" /D \"_WIN64\""
    # export _LINK=/MANIFEST /MACHINE:arm64
    print("using arm architecture")
    os.environ["CL"] = "/D_WIN32_WINNT=0x0A600 /D \"ARM64\" /D \"_ARM64_\""
    os.environ["_LINK_"] = "/MANIFEST /MACHINE:arm64"

  # os.system("nmake -f win32/Makefile.msc AS=ml64 LOC=\"-DASMV -DASMINF -I.\" OBJA=\"inffasx64.obj gvmat64.obj inffas8664.obj\"")
  # os.system("nmake -f win32/Makefile.msc AS=armclang ARCH=arm64 OBJA=\"inffasx64.o gvmat64.o inffas8664.o\"")
  # os.system(".\\configure --host=x86_64-w64-mingw32 CC=x86_64-w64-mingw32-gcc")
  remove_text("./win32/Makefile.msc", "-base:0x5A4C0000")
  res = os.system("nmake -f win32/Makefile.msc")

  print("zlib returncode = ", res)

  if (res != 0):
    sys.exit(res)

  os.chdir(init_directory)
  print("finishing zlib compilation")

def nmake_install():
  init_dir = os.getcwd()
  os.chdir("./httpd")

  out_dir = sys.argv[1]
  out_dir = os.path.relpath(out_dir, ".")

  print(out_dir)

  nmake_install_cmd = f"nmake -f Makefile.win installr INSTDIR=\"{out_dir}\""
  print(nmake_install_cmd)

  res = os.system(nmake_install_cmd)

  os.chdir(init_dir)

  if res != 0:
    return sys.exit(res)
  
  out_dir = sys.argv[1]
  os.chdir(out_dir)

  print("curr dir = ", os.getcwd())
  os.chdir("./bin")

  print_files(".")
  
  
  res = os.system("httpd --help")

  print("httpd --help res = ", res)
  if res != 0:
    return sys.exit(res)

def main():

  os.mkdir("./src")
  os.chdir("./src")

  unzip_tar_files()

  add_mingw_to_path()
  save_awk_to_path()

  delete_old_windows_compiler()
  if os.environ.get("_3PP_PLATFORM") == "windows-arm64":
    apr_uses_base_4gb()
    ap_iconv_remove_base()
    ap_util_remove_base()
    remove_base("./httpd/srclib/apr-util/crypto/apr_crypto_nss.mak","0x6F110000")
    remove_base("./httpd/srclib/apr-util/crypto/apr_crypto_openssl.mak", "0x6F100000")
    remove_base("./httpd/srclib/apr-util/dbd/apr_dbd_freetds.mak", "0x6EF60000")
    remove_base("./httpd/srclib/apr-util/dbd/apr_dbd_mysql.mak", "0x6EF50000")
    remove_base("./httpd/srclib/apr-util/dbd/apr_dbd_odbc.mak", "0x6EF00000")
    remove_base("./httpd/srclib/apr-util/dbd/apr_dbd_oracle.mak", "0x6EF40000")
    remove_base("./httpd/srclib/apr-util/dbd/apr_dbd_pgsql.mak", "0x6EF30000")
    remove_base("./httpd/srclib/apr-util/dbd/apr_dbd_sqlite2.mak", "0x6EF10000")
    remove_base("./httpd/srclib/apr-util/dbd/apr_dbd_sqlite3.mak", "0x6EF20000")
    remove_base("./httpd/srclib/apr-util/dbm/apr_dbm_db.mak", "0x6F000000")
    remove_base("./httpd/srclib/apr-util/dbm/apr_dbm_gdbm.mak", "0x6F010000")
    remove_base("./httpd/srclib/apr-util/ldap/apr_ldap.mak", "0x6EEB0000")

    delete_base_addr()
    empty_file("./httpd/srclib/apr-iconv/build/BaseAddr.ref")
    empty_file("./httpd/os/win32/BaseAddr.ref")

  # starting httpd
  cmake_pcre()
  build_openssl()

  enable_openssl_apr()

  nmake_zlib()

  nmake_windows_builder()
  
  print("starting nmake install")
  nmake_install()

  # finishing httpd
  print("finished installing httpd")
  


if __name__ == '__main__':
  main()
