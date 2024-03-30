create {
  verify { test: "python_test.py" }
  source { patch_version: "chromium.35" }
  package { version_file: ".versions/cpython3.cipd_version" }
}

create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://chromium.googlesource.com/external/github.com/python/cpython"
      tag_pattern: "v%s",

      # Pin to 3.11.x for now.
      version_restriction: { op: LT val: "3.12a0"}
    }
    patch_dir: "patches"
  }
  build {
    # no binutils on mac since it includes some tools like 'ar' that we don't
    # actually want
    tool: "build_support/pip_bootstrap"
    tool: "tools/autoconf"
    tool: "tools/sed"
  }
}


create {
  platform_re: "linux-.*"
  build {
    dep: "static_libs/bzip2"
    dep: "static_libs/libffi"
    dep: "static_libs/libuuid"
    dep: "static_libs/ncursesw"
    dep: "static_libs/openssl"
    dep: "static_libs/readline"
    dep: "static_libs/sqlite"
    dep: "static_libs/xzutils"
    dep: "static_libs/zlib"

    # TODO(chok) - Disabling building PIC copmiled libs to speed up try jobs.
    # Note: This will cause the `libpython.so` compilation step to fail but will allow us to debug `python_mod_gen.py`'s Setup.Local generation faster.
    
    # dep: "static_libs/bzip2_dyn"
    # dep: "static_libs/libffi"
    # dep: "static_libs/libuuid_dyn"
    # dep: "static_libs/ncursesw_dyn"
    # dep: "static_libs/openssl_dyn"
    # dep: "static_libs/readline_dyn"
    # dep: "static_libs/sqlite_dyn"
    # dep: "static_libs/xzutils_dyn"
    # dep: "static_libs/zlib_dyn"

    tool: "build_support/pip_bootstrap"
    tool: "tools/autoconf"
    tool: "tools/binutils"
    tool: "tools/sed"
  }
}

create {
  platform_re: "linux-arm.*|linux-mips.*|linux-riscv.*"
  build {
    tool: "build_support/pip_bootstrap"
    tool: "tools/autoconf"
    tool: "tools/binutils"
    tool: "tools/sed"            # Used by python's makefiles

    tool: "tools/cpython3"
  }
}

upload { pkg_prefix: "tools" }
