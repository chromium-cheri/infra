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


def print_file(file_name):
  print("printing for file ", file_name)
  with open(file_name, "r") as f:
      print("found file")
      print(f.read())
  print("finished printing")

def print_files(dir_name):
    files = os.listdir(dir_name)
    print("starting for " + dir_name)
    for file in files:
      print(file)
    print("ending for " + dir_name)

def find_files(filename, search_path):
    result = []

# Wlaking top-down from the root
    for root, dir, files in os.walk(search_path):
      if filename in files:
        result.append(os.path.join(root, filename))
    return result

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
    print_files(".")

    os.chdir("..")
    os.remove("./LibR/gen_test_char.exe")
    os.rename("./tools/gen_test_char.exe", "./LibR/gen_test_char.exe")

    # arm-64 might need a retry
    os.chdir(init_directory)
    os.chdir("./httpd")


    print("retry - nihar")
    os.remove("./srclib/apr/include/apr_escape_test_char.h")
    os.system(".\\srclib\\apr\\LibR\\gen_test_char.exe > .\\srclib\\apr\\include\\apr_escape_test_char.h")


    res = subprocess.run(["nmake", "-f", "Makefile.win", "_buildr", "CPU=ARM64"])

    if res.returncode != 0:
      print("failed second time")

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
        print("completed compiling windows - nihar")
        os.chdir(init_directory)
        return 0
    else:
      os.chdir(init_directory)
      print("gcc success")
      return sys.exit(res.returncode)



    # print_files(".")
    # print_files("./srclib/apr/LibR")
    # os.chdir("./srclib/apr/LibR")
    # print_files(".")
    # os.chdir("../../../../../../../../../../../../../../../../../..")
    # find_files("file.exe", ".")

    return 1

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
        print("nihar replaced crypto 0 with 1")
        f.write(line.replace("0", "1"))
      else:
        f.write(line)

def print_lines_with_line_numbers(file):
  with open(file) as f:
    lines = f.readlines()
  with open(file, "w") as f:
    i = 1
    for line in lines:
      print(str(i) + " " + line)
      i+= 1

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
        print("replacing line ", text_in_line)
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
        print("found ", text_start)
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

def apr_uses_x64():
  # CFG="apr - Win32
  with open("./httpd/Makefile.win", "r") as f:
    lines = f.readlines()
  with open("./httpd/Makefile.win", "w") as f:
    for line in lines:
      if "CFG=\"apr - Win32" in line:
        print("nihar replaced apr make settings to x64 build")
        f.write(line.replace("Win32", "x64"))
      else:
        f.write(line)

def hardcode_vswhere_result():
  with open("./bin/phpsdk_setshell.bat", "r") as f:
    lines = f.readlines()
  with open("./bin/phpsdk_setshell.bat", "w") as f:
    # vswhere_print = "%~dp0\\vswhere -nologo -version !PHP_SDK_VS_RANGE! -requires Microsoft.VisualStudio.Component.VC.Tools.!APPEND! -property installationPath -format text"
    vswhere_error = "echo Could not determine \'%PHP_SDK_VS%\' directory"
    replace_next = False
    for line in lines:
      if vswhere_error in line:
        replace_next = True
        print("found vs replace - nihar")
        continue
      if replace_next:
        replace_next = False
        line = "set PHP_SDK_VC_DIR=C:\\b\\s\\w\\ir\\cache\\windows_sdk\\VC"
      f.write(line)
      # print(line)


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
  unzip_tar_file("../zlib-1.2.13.tar.gz", "zlib-1.2.13", "zlib", ".")

  unzip_zip_file("../winlibs-x86_64-posix-seh-gcc-12.2.0-mingw-w64ucrt-10.0.0-r4.zip", ".")
  unzip_zip_file("../gawk-3.1.6-1-bin.zip", "./gawk-3.1.6-1")
  unzip_zip_file("../sed-4.2.1-bin.zip", "./sed")
  unzip_zip_file("../re2c-3.0.zip", ".")
  

def setup_php_env():
  init_directory = os.getcwd()

  res = subprocess.run(["git", "clone", "--depth=1", "https://github.com/php/php-sdk-binary-tools.git"])
  
  if (res.returncode != 0):
    print("git clone inside php failed")
    return sys.exit(res.returncode)
  os.chdir("./php-sdk-binary-tools")
  print(os.environ["PATH"])
  #print(os.environ["VSINSTALLIDIR"])
  # os.environ["VSINSTALLDIR"] = "C:\\b\\s\\w\\ir\\cache\\windows_sdk"
  # print(os.environ.get("VSINSTALLDIR"))
  # subprocess.run(["bin/vswhere"])
  # os.system("bin\\vswhere -nologo -version [15,16) -property installationPath -format text")
  hardcode_vswhere_result()

  
  res = subprocess.run(["phpsdk-vs16-x64.bat"])

  if (res.returncode != 0):
    print("phpsdk-vs16-x64.bat inside php failed")
    return sys.exit(res.returncode)
  
  print("phpsdk-vs16-x64.bat complete")
  
  res = subprocess.run(["bin\\phpsdk_buildtree.bat", "phpdev"])
  if (res.returncode != 0):
    print("phpsdk_buildtree.bat inside php failed")
    return sys.exit(res.returncode)
  print("phpsdk_buildtree.bat complete")
  
  print(os.getcwd())
  print_files(".")

  os.chdir("./bin")
  php_sdk_path = os.getcwd()
  os.environ["PATH"] = php_sdk_path + ";"  + os.environ["PATH"]

  os.chdir(init_directory)

def nmake_zlib():
  print("starting zlib compilation")
  init_directory = os.getcwd()

  os.chdir("./zlib")

  os.environ["CL"] = "/D_WIN32_WINNT=0x0A600 /D \"ARM64\" /D \"_ARM64_\""
  os.environ["_LINK_"] = "/MANIFEST /MACHINE:arm64"

  # os.system("nmake -f win32/Makefile.msc AS=ml64 LOC=\"-DASMV -DASMINF -I.\" OBJA=\"inffasx64.obj gvmat64.obj inffas8664.obj\"")
  # os.system("nmake -f win32/Makefile.msc AS=armclang ARCH=arm64 OBJA=\"inffasx64.o gvmat64.o inffas8664.o\"")
  # os.system(".\\configure --host=x86_64-w64-mingw32 CC=x86_64-w64-mingw32-gcc")
  remove_text("./win32/Makefile.msc", "-base:0x5A4C0000")
  res = os.system("nmake -f win32/Makefile.msc")

  print("zlib returncode = ", res)

  print_files(".")
  os.chdir(init_directory)
  print("finishing zlib compilation")

def build_php_deps():
  nmake_zlib()

def compile_re2c():
  init_directory = os.getcwd()
  print("compiling re2c")
  os.chdir("./re2c-3.0")
  print_files(".")
  print_files("./lib")
  print_files("./include")
  res = os.system("mkdir .build && cd .build && cmake .. && cmake --build .")

  print("compile_re2c cmake = ", res)

  os.chdir("./.build")
  save_current_to_path()

  os.chdir(init_directory)

def nmake_php():
  init_directory = os.getcwd()
  setup_php_env()
  print("completed php setup")

  print("building php library deps")
  build_php_deps()
  print("completed building php library deps")
  if os.environ.get("_3PP_PLATFORM") == "windows-arm64":
    unzip_tar_file("../php-8.2.5.tar.gz", "php-8.2.5", "php", ".")
    os.mkdir("deps")
    # os.chdir("./deps")
    # os.chdir("./include")
    # save_current_to_path()
    # os.chdir("../lib")
    # save_current_to_path()
    # os.chdir("../bin")
    # # save_current_to_path()
    # os.chdir("../../sed/bin")
    # # save_current_to_path()
    # os.chdir("../..")
    # compile_re2c()
    os.chdir("./php")

  res = os.system("buildconf")
  if res != 0:
    print("buildconf failed")
    return sys.exit(res)
  print("buildconf completed")
  # res = subprocess.run(["configure.bat", "--help"])
  os.system("configure --help")

  print("configure --help complete")
  
  # res = subprocess.run(["configure.bat", "--disable-cli"])
  os.system("configure --without-iconv --disable-all --with-zlib=\"../deps/zlib\" --enable-cli --enable-$remains")

  print("configure.bat complete")
  print_file("./configure.bat")
  # print_lines_with_line_numbers("./configure.js")
  print_files(".")
 # _USE_32BIT_TIME_T
  # replace_line("./win32/build/config.w32.h.in", "_USE_32BIT_TIME_T", "")
  # replace_line("./win32/build/confutils.js", " /wd4996 /D_USE_32BIT_TIME_T=1 ", " /wd4996 ")
  # replace_line_till("./ext/sqlite3/libsqlite/sqlite3.c", "defined(_USE_32BIT_TIME_T)", "#endif")
  # add_to_end_of_file("./win32/build/config.w32.h.in", "#define _USE_64BIT_TIME_T 1")


  
  print_file("./sapi/cli/php_cli_server.c")
  res = subprocess.run(["nmake"])

  if (res.returncode != 0):
    print("nmake inside php failed")
    return sys.exit(res.returncode)

  os.chdir(init_directory)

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

def add_awk_to_path():
  tools_prefix = get_tools_prefix()
  awk_path = tools_prefix + "\\usr\\bin"
  os.environ["PATH"] = os.environ.get("PATH") + ";" + awk_path

def add_mingw_to_path():
  tools_prefix = get_tools_prefix()
  mingw_path = tools_prefix + "\\mingw64\\bin"
  os.environ["PATH"] = os.environ.get("PATH") + ";" + mingw_path

def nmake_install():
  init_dir = os.getcwd()
  os.chdir("./httpd")

  res = os.system("nmake -f Makefile.win installr INSTDIR=../out")

  print_files("../out")
  print_files("../out/bin")
  print_files("../out/include")
  print_files("../out/lib")
  print_files("../out/modules")
  os.chdir(init_dir)
  if res != 0:
    return sys.exit(res)

def main():

  os.mkdir("./src")
  os.chdir("./src")

  # Iterate over the list of files.

  # print_files(os.path.join(sys.argv[2], ".cipd\\pkgs"))
  # print_files(os.path.join(sys.argv[2], "include\\openssl"))
  print_files("../.")
  unzip_tar_files()
  print_files(".")
  # save_mingw_to_path()
  # save_awk_to_path()
  res = os.system("awk --help")
  print("awk res = ", res)
  if res != 0:
    sys.exit(1)
  print("nihar - path")
  print(os.environ.get("PATH"))
  print_files("C:\\b\\s\\w\\ir\\x\\w\\3pp\\wd\\tools\\httpd-php\\windows-arm64\\httpd2.4.55.php8.2.5.chromium.5\\tools_prefix\\bin")
  print_files("C:\\b\\s\\w\\ir\\x\\w\\3pp\\wd\\tools\\httpd-php\\windows-arm64\\httpd2.4.55.php8.2.5.chromium.5\\tools_prefix")

  add_mingw_to_path()
  add_awk_to_path

  test = os.system("awk --help")

  print("awk res = ", test)

  if (test != 0):
    sys.exit(1)

  

  # os.mkdir("./httpd/srclib/openssl")
  # shutil.copytree(os.path.join(sys.argv[2], "include\\openssl"), './httpd/include/openssl')


  delete_old_windows_compiler()
  # apr_uses_x64()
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

  nmake_windows_builder()
  
  print("starting nmake install - nihar")
  nmake_install()

  # finishing httpd

  print("finished installing httpd")
  print("starting php installation")

  nmake_php()

  


  


if __name__ == '__main__':
  main()
