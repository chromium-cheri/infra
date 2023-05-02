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


def print_lines_with_line_numbers(file):
  with open(file) as f:
    lines = f.readlines()
  with open(file, "w") as f:
    i = 1
    for line in lines:
      print(str(i) + " " + line)
      i+= 1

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
  unzip_tar_file("../zlib-1.2.13.tar.gz", "zlib-1.2.13", "zlib", ".")

def setup_env_variables():
  # assume we are in /bin inside php-sdk-binary-tools
  init_directory = os.getcwd()
  os.chdir("..")
  sdk_tools_dir = os.getcwd()

  php_sdk_bin_path = sdk_tools_dir + "\\bin"
  php_msys2_bin_path = sdk_tools_dir + "\\msys2\\usr\\bin"


  os.environ["PHP_SDK_VC_DIR"] = "C:\\b\\s\\w\\ir\\cache\\windows_sdk\\VC"
  os.environ["PATH"] = php_sdk_bin_path + ";" + php_msys2_bin_path + ";" + os.environ.get("PATH")
  

  os.chdir(init_directory)


def setup_custom_php_env():
  init_directory = os.getcwd()

  res = subprocess.run(["git", "clone", "--depth=1", "https://github.com/php/php-sdk-binary-tools.git"])
  
  if (res.returncode != 0):
    print("git clone inside php failed")
    return sys.exit(res.returncode)
  os.chdir("./php-sdk-binary-tools")
  os.chdir("./bin")
  
  print("setting vars")
  res = os.system("phpsdk_setvars.bat")

  if res != 0:
    print("setvars failed with ret code ", res)
    return sys.exit(res)
  
  os.chdir(init_directory)

def setup_php_env():
  init_directory = os.getcwd()

  res = subprocess.run(["git", "clone", "--depth=1", "https://github.com/php/php-sdk-binary-tools.git"])
  
  if (res.returncode != 0):
    print("git clone inside php failed")
    return sys.exit(res.returncode)
  os.chdir("./php-sdk-binary-tools")
  print(os.environ)
  #print(os.environ["VSINSTALLIDIR"])
  # os.environ["VSINSTALLDIR"] = "C:\\b\\s\\w\\ir\\cache\\windows_sdk"
  # print(os.environ.get("VSINSTALLDIR"))
  # subprocess.run(["bin/vswhere"])
  # os.system("bin\\vswhere -nologo -version [15,16) -property installationPath -format text")
  hardcode_vswhere_result()
  print(os.environ)

  
  res = os.system("phpsdk-starter.bat -c vc15 -a arm64")
  print_files(".")

  if (res != 0):
    print("phpsdk-start.bat -c vc15 -a arm64 inside php failed")
    return sys.exit(res)
  
  print("phpsdk-start.bat -c vc15 -a arm64 complete")
  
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
  setup_custom_php_env()
  print("completed php setup")

  print("building php library deps")
  build_php_deps()
  print("completed building php library deps")
  if os.environ.get("_3PP_PLATFORM") == "windows-arm64":
    unzip_tar_file("../php-8.2.5.tar.gz", "php-8.2.5", "php", ".")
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
  res = os.system("configure --without-iconv --disable-all --with-zlib=\"../zlib\" --enable-cli --enable-$remains")

  if res != 0:
    print("configure failed = ", res)
    return sys.exit(res)
  print("configure.bat complete")
  # print_file("./configure.bat")
  # print_lines_with_line_numbers("./configure.js")
  print_files(".")
 # _USE_32BIT_TIME_T
  # replace_line("./win32/build/config.w32.h.in", "_USE_32BIT_TIME_T", "")
  # replace_line("./win32/build/confutils.js", " /wd4996 /D_USE_32BIT_TIME_T=1 ", " /wd4996 ")
  # replace_line_till("./ext/sqlite3/libsqlite/sqlite3.c", "defined(_USE_32BIT_TIME_T)", "#endif")
  # add_to_end_of_file("./win32/build/config.w32.h.in", "#define _USE_64BIT_TIME_T 1")


  
  # print_file("./sapi/cli/php_cli_server.c")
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

  print("nihar - path")
  print(os.environ.get("PATH"))
  add_mingw_to_path()

  nmake_php()


if __name__ == '__main__':
  main()
