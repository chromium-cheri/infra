# Python VirtualEnv

[TOC]

Lots of infrastructure, building, and testing code is built using Python. Chrome
operations supports the deployment, management, and augmentation of basic Python
installation on infrastructure systems.

Chrome Operations currently supports **Python 2.7** on Windows, Linux, and Mac
OSX.

## Python Packages and VirtualEnv

Chrome Operations provides a bundled Python distribution. This Python
distribution is hermetic, ignoring system packages and software. The set of
packages available by default to a bundled Python version is fixed and deployed
within that bundle.

Using Python bundles enables Chrome Operations and its clients (you) to reliably
create Python package sets, canary new Python distributions, and deploy bug- and
security fixes independently from underlying Operating System updates. This
results in reliability and long-term reproducibility of Python code and
operations.

With a hermetic Python bundle, traditional methods of deploying Python packages
(e.g., `pip`) are not available. Python hermetic bundle environments are
read-only, as they must be to satisfy hermeticity. Chrome Operations recognizes
that clients need to oftentimes augment default Python packages with additional
Python packagses in order to access the full set of features that they require.

A client wishing to install Python packages can create a
[VirtualEnv](http://docs.python-guide.org/en/latest/dev/virtualenvs/) from the
hermetic Python bundle and install the required additional packages there.
A VirtualEnv is a cloned Python environment that builds off a base Python by
augmenting it with a local package installation. VirtualEnv is the closest
standardized technology that the Python community offers for specifying and
installing Python packages outside of the core Python installation.

Code that requires additional Python packages will begin with a read-only
hermetic python bundle and augment it with specific packages using a VirtualEnv,
producing a final Python environment that is fully specified and completely
under their control.

Chrome Operations has developed a tool called [vpython](vpython.md) to make the
specification, instantiation, and execution of VirtualEnv simple and reliable.
For more information, please read the [vpython](vpython.md) page.

## FAQ

### Why not System Python?

POSIX systems typically include their own version of system Python and a set of
associated packages composed of:

* Packages that are part of the Python distribution.
* Additional system packages installed via the system package manager (e.g.,
  `apt-get`, `dpkg`).
* Additional packages pulled in during installation of Python-based tooling.
* Packages installed via Puppet.
* Packages installed by users manually via `pip`.

Because these sets of packages widely vary with the version and lifecycle of a
given system, they are not suitable for hard dependencies for infrastructure,
build, or test code.

Further, upgrading system Python involves upgrading all of the system software
and packages that depend on that Python. This makes system Python upgrades
necessarily heavy operations instead of the quick low-risk agility enabled by
using non-system bundles.

## Python on Infra Systems

Python versioning and dependencies have traditionally been managed differently
on different platforms. This is both a consequence of the fundamental
differences between those platforms and the native offerings of those platforms:

* Windows Python through `depot_tools` bootstrap.
* Linux and Mac Python is whatever the native operating system provides.

For security- and bug-related reasons, a higher standard of Python package
management is required on many systems. This is being pursued using hermetic
deployable Python bundles built on top of CIPD. For more information, see the
[Python packaging](../packaging/python.md) section.

Python bundles are installed on and used in various parts of the system:

* A system-level bundle is deployed for system foundation software.
  * On Windows, this is installed at: `C:\infra-system\bin\python.exe`
  * On Mac and Linux, this is installed at: `/opt/infra-system/bin/python`
* A Python bundle is used per-build to run the Recipe Engine and its associated
  software, including building and testing code.
  * On BuildBot, this is implemented using
    [cipd_bootstrap_v2](https://chromium.googlesource.com/chromium/tools/build/+/master/scripts/slave/cipd_bootstrap_v2.py).
  * On LUCI, this is installed in the `luci-config` Swarming Task Template.
* For Legacy reasons, Windows systems still have a Python bundle installed
  in their build root `depot_tools` directory.
