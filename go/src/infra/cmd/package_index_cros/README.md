# Package index pregenerator

A script to generate build artifacts for Chrome OS packages.

WARNING: this script is only manually tested for very limited purposes and
by very limited engineer. The engineer tried to list possible
pitfalls here but certainly missed something. Use at your own
risk.

## Overview

The ultimate goal for the script is to generate input for
[`package_index`] which makes references available for Chrome on Codesearch
page. The script should help to reuse [`package_index`] for ChromeOS purposes.

Currently, it is able to generate, fix and merge:

- compile_commands.json
- gn_targets.json
- build dir (generated source files, ninja artifacts etc)

## Usage

1. Clone [`package_index_cros`] somewhere in Chrome OS checkout. E.g
   `chromeos/package_index_cros`, `chromeos/tmp/package_index_cros`. The
   script needs `chromite` in one of parent directories.

   You can clone the script as part of infra repo (see
   [Chromium checkout instructions]):

   ```bash
   fetch --nohooks infra
   ```

1. Run `(cd /path/to/package_index_cros && python3 -m bin.run --help)`
   for details.
1. You can also use legacy `main.py`:
    1. Make `/path/to/package_index_cros/main.py` executable.
    1. Run `/path/to/package_index_cros/main.py --help`.

## Local usage

NOTE: same chroot notation used as in
[ChromiumOS](https://chromium.googlesource.com/chromiumos/docs/+/HEAD/developer_guide.md#typography-conventions).

Side effect of the `compile_commands.json` generator is that it can be used
locally with clangd.

1. Install [`package_index_cros`] with steps above.
1. Install [clangd].
1. Build packages and preserve build targets:

   ```bash
   (inside)
   $ cros-workon-${BOARD} start package1 package2 package3
   $ FEATURES="noclean test" emerge-${BOARD} package1 package2 package3
   ```

1. Generate `compile_commands.json`:

   ```bash
   (outside)
   $ (cd /path/to/package_index_cros/ && \
     python3 -m bin.run \
     --with-tests \
     --compile-commands \
     /path/to/clangd/compile/commands/dir/compile_commands.json \
     package1 package2 package3 \
    )
   ```

   Where:

   - `--with-tests` indicates that packages were built with tests.
   - `--compile-commands /some/path/compile_commands.json` will store
     tells the script to generate compile commands and store it in given file.
   - packages: which packages you want to include. Compile commands will
     include these packages plus their dependencies of unlimited depth.
     You can skip packages, then compile commands will be generated for all
     available and supported packages (may take a while because of build).
   - Optional `--build-dir ${some_dir}` will create a dir and merge all
     packages' build dirs and generated files there. Can be useful when
     working with proto files but fully optional.

   NOTE: The existing `${some_dir}` is removed each script run. Be careful
   with that axe.

1. Bosh. Done. Now you can use clangd and click references in your
   favorite IDE.

NOTE: The script does not clean up after itself. You might want to use
`cros_sdk clean`.

NOTE: The script has deprecated `--with-build` option which builds packages
before generating compile commands. The option is not supported and
flaky. Prefer building packages manually.

### Cover all packages

To have as many packages as possible in compile commands, build all the packages
and run the script on top level packages:

```bash
(inside)
$ FEATURES="noclean" build_packages \
  --board ${BOARD} \
  --no-usepkg --no-usepkgonly \
  --withtest --withdev --withfactory

$ FEATURES="noclean" cros_run_unit_tests --board ${BOARD}

(outside)
$ (cd /path/to/package_index_cros/ && \
  python3 -m bin.run \
  --with-tests \
  --compile-commands \
  /path/to/clangd/compile/commands/dir/compile_commands.json \
  virtual/target-chromium-os virtual/target-chromium-os-test \
  virtual/target-chromium-os-dev virtual/target-chromium-os-factory \
  virtual/target-chromium-os-factory-shim \
)
```

## Testing

The package uses [`pytest`] for running unit tests via [`chromite/run_tests`]
for an appropriate environment.

You can run tests with the following command:

```bash
(outside)
$ (cd /path/to/package_index_cros/ && \
   python3 -m bin.run_tests --quickstart -- ./ \
)

# Or old way
$ (cd /path/to/package_index_cros/ && \
   ./test_main.py --quickstart -- ./ \
)
```

Run `python3 -m bin.run_tests --help` for details.

<!-- Links -->

[`chromite/run_tests`]: https://source.chromium.org/chromiumos/chromiumos/codesearch/+/main:chromite/scripts/run_tests.py;drc=4a0812b7e59f4d166c6574c7f8a8d8c7b6bfe566
[chromium checkout instructions]: https://chromium.googlesource.com/chromium/src/+/main/docs/linux/build_instructions.md#get-the-code
[clangd]: go/clangd
[`package_index`]: https://source.chromium.org/chromium/infra/infra/+/main:go/src/infra/cmd/package_index
[`package_index_cros`]: https://source.chromium.org/chromium/infra/infra/+/main:go/src/infra/cmd/package_index_cros
[`pytest`]: https://docs.pytest.org/en/latest
