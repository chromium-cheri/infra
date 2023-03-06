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
  res = subprocess.run(["nmake", "/f", "Makefile.win", "_buildr"])
  print("exit process for nmake is %d" % res.returncode)
  if (res.returncode != 0):
    print("nmake /f Makefile.win _buildr failed")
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

def convert_single_path(relative_path):
  # init_path = "C:/b/s/w/ir/cache/windows_sdk/win_sdk/bin"
  # relative path is an array in form ["..", "dir1", "dir2"]
  init_path = os.path.join("C:\\b\\s\\w\\ir\\cache\\windows_sdk")
  
  assert relative_path[0] == '..' and (relative_path[1] == '..' or relative_path[1] == '..\\')
  if len(relative_path) == 2:
    return init_path
  res = os.path.join(init_path, *relative_path[2:])
  
  return res

def convert_relative_to_absolute_path(relative_path_list):
  full_path_result = ""
  for relative_path in relative_path_list:
    if len(full_path_result) > 0:
      full_path_result += ";"
    full_path_result += convert_single_path(relative_path)
  return full_path_result

def export_x86_variables(env_json):

  env_map = env_json["env"]
  print("export x86 start")
  for key,value in env_map.items():
    print(key)
    new_env_value = convert_relative_to_absolute_path(value)
    # if key is path then just add it to start, else replace
    if key == "PATH":
      os.environ[key] = new_env_value + ";" +  os.environ.get("PATH")
    else:
      os.environ[key] = new_env_value
    
  print("export x86 end")
    
  

def setup_x86_env():
  # C:\b\s\w\ir\cache\windows_sdk\VC\Tools\MSVC\14.14.26428\bin\HostX64\x86
  # C:\b\s\w\ir\cache\windows_sdk\win_sdk\bin
  if os.path.exists('C:/b/s/w/ir/cache/windows_sdk/win_sdk/bin'):
    print("x86 path exists")    
    init_directory = os.getcwd()
    os.chdir("C:/b/s/w/ir/cache/windows_sdk/win_sdk/bin")
    env_json = ""
    with open('SetEnv.x86.json', 'r') as f:
        env_json = json.load(f)

    export_x86_variables(env_json)
    print(env_json["env"])
    os.chdir(init_directory)
  else:
    print("x86 path does not exist")

  path_str = os.environ.get('PATH')
  path_split = path_str.split(";")
  x_86_path = ""
  x_64_path = ""
  for path in path_split:
    if not path.endswith("x64"):
      if len(x_86_path) > 0:
        x_86_path += ";"
      x_86_path += path
    else:
      if len(x_64_path) > 0:
        x_64_path += ";"
      x_64_path += path
  os.environ["PATH"] = x_86_path + ";" + x_64_path

def main():
  
  print("PATH:")
  print(os.environ.get('PATH'))
  # print("VSINSTALLDIR:")
  # print(os.environ.get('VSINSTALLDIR'))
  # print("VCINSTALLDIR:")
  # print(os.environ.get('VCINSTALLDIR'))
  # print("INCLUDE:")
  # print(os.environ.get('INCLUDE'))
  # print("VCToolsInstallDir:")
  # print(os.environ.get('VCToolsInstallDir'))
  # print("LIB:")
  # print(os.environ.get('LIB'))

  os.mkdir("./src")
  os.chdir("./src")
  # C:\b\s\w\ir\cache\windows_sdk\VC\Tools\MSVC\14.14.26428\bin\HostX64\x86
  
  # def print_files(directory):
  #   for file in os.listdir(directory):
  #       print(file)
  # print("files x86 start")
  # print_files("C:/b/s/w/ir/cache/windows_sdk/VC/Tools/MSVC/14.14.26428/bin/HostX64/x86")
  # print("files x86 end")

  # print("files x64 start")
  # print_files("C:/b/s/w/ir/cache/windows_sdk/VC/Tools/MSVC/14.14.26428/bin/HostX64/x64")
  # print("files x64 end")

  setup_x86_env()

  print("PATH:")
  print(os.environ.get('PATH'))

  # print("VSINSTALLDIR:")
  # print(os.environ.get('VSINSTALLDIR'))
  # print("VCINSTALLDIR:")
  # print(os.environ.get('VCINSTALLDIR'))
  # print("INCLUDE:")
  # print(os.environ.get('INCLUDE'))
  # print("VCToolsInstallDir:")
  # print(os.environ.get('VCToolsInstallDir'))
  # print("LIB:")
  # print(os.environ.get('LIB'))

  unzip_tar_files()

  delete_old_windows_compiler()

  cmake_pcre()

  nmake_windows_builder()


if __name__ == '__main__':
  main()
