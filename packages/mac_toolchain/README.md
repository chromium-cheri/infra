# Ephemeral Xcode Installer for Mac

The purpose of this package is to provide tools for temporary Xcode
installations, e.g. to build and test Chrome / Chromium on Mac OS X and iOS.

Specifically, it provides tools for creating appropriate Xcode CIPD packages and
then installing them on demand on bots and developer machines.

## Installation

The preferred method of installing this package is through a shim with
[VPython](https://chromium.googlesource.com/infra/infra/+/master/doc/users/vpython.md)
dependencies.

Create a shim script called `mac_toolchain`:

```python
#!/usr/bin/env vpython

# [VPYTHON:BEGIN]
# wheel: <
#   name: "infra/python/wheels/mac_toolchain-py2"
#   version: "version:0.1.0"
# >
# [VPYTHON:END]

import os
import sys
import mac_toolchain

DEFAULT_DIR = os.path.join(os.path.dirname(__file__), 'mac_tools')
DEFAULT_XCODE_VERSION = '8E2002'

if __name__ == '__main__':
  mac_toolchain.install_cmd(
    default_xcode_version=DEFAULT_XCODE_VERSION,
    default_dir=DEFAULT_DIR)
```

The arguments to `mac_toolchain.install_cmd` are optional, and can be
overwritten by command line flags. If these defaults are not provided, the
corresponding command line arguments become required. For usage information,
run:

     mac_toolchain --help

_Note_: do _not_ call your shim `mac_toolchain.py`, otherwise it will try to
import itself recursively. Just `mac_toolchain` (without `.py`), or any other
name is fine.

That's it! Make this script executable, and you can run it anywhere - on
buildbot slaves, on swarming bots or on your workstation, as long as `vpython`
executable is in your `PATH`. Which, if you are working on Chrome, will be
provided to you by
[`depot_tools`](https://chromium.googlesource.com/chromium/tools/depot_tools.git).

Note, that you don't have to install any software or download anything.  The
script (actually, `vpython`) will do this for you under the hood.

If you prefer to provide your own command-line arguments, you can use the
library method `mac_toolchain.install(xcode_version='xxx', output_dir='...')`.

### Alternatives

Since this is a standard Python package, you can also install it by running
`./setup.py install`, or by creating a wheel or an egg and installing it through
`pip`. Note, however, that these methods are not easily portable to environments
such as running on a bot, and are therefore discouraged.

## Upgrading to a new version of `mac_toolchain`

Note the `version:0.1.0` specification above within the `VPYTHON` section.  When
a new version of `mac_toolchain` comes out you can upgrade to the latest version
simply by changing the version string.

In this model, your version of `mac_toolchain` is _pinned_ to the version you
selected. Thus, when a new version comes out, it will not affect (and
potentially break) your build.

However, remembering to roll the pin for every new version may not always be
convenient, and you may choose to run the latest version by default, at the risk
of being broken by new `mac_toolchain` releases.  For this, simply specify
`version:latest` instead of a specific revision.

## Releasing a new version of `mac_toolchain`

After you modified the `mac_toolchain` source code and committed your change,
you need to create and upload a new `vpython` wheel:

    make release

This builds a Python wheel and uploads it to CIPD where `vpython` can later find
it. Note, that the release script will check that your changes are indeed
committed, that your current checkout is at the top of `origin/master`, and that
there is no CIPD package with the same version number already uploaded.

Once it succeeds, the new version is marked as `latest`, and becomes immediately
available for use in a `vpython` shim.

## Creating a new Xcode package

Similarly to the above, create a shim `package_mac_toolchain`:

```python
#!/usr/bin/env vpython

# [VPYTHON:BEGIN]
# wheel: <
#   name: "infra/python/wheels/mac_toolchain-py2"
#   version: "version:0.1.0"
# >
# [VPYTHON:END]

import sys
import mac_toolchain

if __name__ == '__main__':
  mac_toolchain.package_cmd()
```

Download the Xcode zip file from your Apple's Developer account, unpack it, and
point the script at the resulting `Xcode.app`.

Since packaging Xcode is intended to be run manually, the `package_cmd` method
does not take any defaults, and the script explicitly requires the user to
provide the location of the `Xcode.app` container.

An equivalent library method is `mac_toolchain.package()`.
