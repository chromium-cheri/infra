# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Allows uniform cross-compiliation, version tracking and archival for
third-party software packages (libs+tools) for distribution via CIPD.

The purpose of the Third Party Packages recipe/module is to generate CIPD
packages of statically-compiled software for distribution in the Chrome
Operations continuous integration fleet.

Each folder in here represents a single software package, and contains
instructions on how to fetch the sources, compile them, and where to upload them
in CIPD. Packages may have varying instructions for creating them based on the
target operating system and/or architecture.

Target os and architecture uses the CIPD "${os}-${arch}" (a.k.a. "${platform}")
nomenclature, which is currently defined in terms of Go's GOOS and GOARCH
runtime variables. This is somewhat arbitrary, but has worked well so far for
us.

#### Cross Compilation

Third party packages are currently compiled on linux using the
'infra.tools.dockerbuild' tool from the infra.git repo. This uses a sligthly
modified version of the [dockcross] Docker cross-compile environment. Windows
and OS X targets are built using the ambient host environment (boo).

As such, we can support all the architectures implied by dockcross, including:
  * linux-arm64
  * linux-armv6l
  * linux-mips32
  * linux-mips64
  * linux-386
  * linux-amd64

On windows the install script will be invoked within the context of the
`windows_sdk` recipe module (so the standard chromium windows compiler toolchain
is available).

[dockcross]: https://github.com/dockcross/dockcross

#### Package Names

Packages are named by the folder that contains their definition file (3pp.pb)
and build scripts. It's preferable to have package named after software that it
contains. However, sometimes you want multiple major versions of the software to
exist side-by-side (e.g. pcre and pcre2, python and python3, etc.). In this
case, have two separate package definition folders.

#### Versions

Every package will try to build the latest identifiable semver of its source, or
will attempt to build the semver requested as an input property to the
`third_party_packages` recipe. This semver is also used to tag the uploaded
artifacts in CIPD.

Because some of the packages here are used as dependencies for others (e.g.
curl and zlib are dependencies of git, and zlib is a dependency of curl),
each package used as a dependency for others should specify its version
explicitly. So e.g. zlib and curl specify their source versions, but git and
python float at 'head', always building the latest version identified.

When building a floating package (e.g. python, git) you may also explicitly
state the symver that you wish to build as part of the recipe invocation.

The symver of a package (either specified in the package definition, in the
recipe properties or discovered while fetching its source code (e.g. latest git
tag)) is also used to tag the package when it's uploaded to CIPD.


#### Dependencies

Dependencies are very simple in 3pp; since everything here is built statically,
you need to list the full set of transitive dependencies in your 3pp.pb file
for the target you're building, so that your install script will get the
prefixes to all the libraries and headers that your program depends on.

The 3pp recipe will raise an error if you depend on something which has
a dependency that's not listed in your package's 'deps' line.

#### Package format + spec (3pp.pb)

Each folder here contains an instruction manifest (3pp.pb), as well as
scripts, patches and/or utility tools to build the software from source.

The spec is a Text Proto document specified by the [spec.proto] schema. The
schema isn't used by the recipe, just to specify and document the format of
3pp.pb.

The manifest is broken up into two main sections, "create" and "upload".

[spec.proto]: /recipes/recipe_modules/third_party_packages/spec.proto

#### Create

Create is a list of instructions on how to fetch+build+test the package.  Each
instruction block contains a "match" field which works as a regex on the
${platform} value. All matching patterns apply in order, and non-matching
patterns are skipped. Each section is applied with a dict.update for each member
message (i.e. ['source'].update, ['build'].update, etc.) to build a singular
Create message for the current platform.

Once all the create instructions are merged (see schema for all keys that can be
present), the actual creation takes place.

Note that "source" and "install" are REQUIRED in the final merged instruction
set. All other fields are optional.

##### Source

The source is used to fetch the raw sources for assembling the package. In some
cases the sources may actually be binary artifacts (e.g. prebuilt windows
installers).

The source is unpacked to some directory:

  * `git` - This checks out the latest semver tag in the repo.
  * `cipd_tar` - This fetches a source tallball uploaded as a cipd package (i.e.
    the cipd package contains a single archive file).
  * `github_release` - This hits the 'releases' github API for the specified
    repo and pulls the asset indicated by the `asset_re` field. The asset is
    left alone for the install script to manipulate.
  * `script` - Used for "weird" packages which are distributed via e.g.
    an HTML download page.

##### Install

Installation occurs by invoking the script indicated by the 'install' field
(with the appropriate interpreter, depending on the file extension) like:

    bash install.sh "$install_args[*]" "$PREFIX" "$DEPS_PREFIX"

Where:

  * The current working directory is the base of the source checkout.
  * `$install_args` are any additional arguments specified in the 3pp.pb file
  * `$PREFIX` is the directory which the script should install everything to;
    this directory will be archived into CIPD verbatim.
  * `$DEPS_PREFIX` is the path to a prefix directory containing the union of all
    of your packages' transitive deps. For example, all of the headers of your
    deps are located at `$DEPS_PREFIX/include`. This directory also contains
    all of the tools you depend on (and $DEPS_PREFIX/bin is automatically put
    into $PATH).

##### Test

After the package is built it can be optionally tested. Your test script will
get the path to the generated-but-not-yet-uploaded cipd package file and it can
do whatever testing it needs to it (exiting non-zero if something is wrong). You
can use `cipd pkg-deploy /path/to/cipd.pkg -root /path/to/extract/dir` to deploy
it locally.

##### Upload

Once the test comes back positive, the cipd package will be uploaded to cipd and
registered with the prefix indicated in your 3pp.pb file. The upload path is
constructed as:

    <prefix>/<pkg_name>/${platform}

So for example with the prefix `infra`, `bzip2` on linux-amd64 would be uploaded
to `infra/bzip2/linux-amd64` and tagged with the version that was built (e.g.
`version:1.2.3`).
"""

from pkg_resources import parse_version
import re

from google.protobuf import json_format as jsonpb
from google.protobuf import text_format as textpb

from recipe_engine import recipe_api

from . import spec_pb2
from .workdir import Workdir
from .cipd_spec import CIPDSpec
from .resolved_spec import ResolvedSpec, parse_tool, tool_platform
from .exceptions import DuplicatePackage, UnsupportedPackagePlatform

from . import s0_create


class ThirdPartyPackagesApi(recipe_api.RecipeApi):
  def __init__(self, **kwargs):
    super(ThirdPartyPackagesApi, self).__init__(**kwargs)
    # map of name -> (base_path, spec_pb2.Spec)
    self._loaded_specs = {}
    # map of (name, platform) -> ResolvedSpec
    self._resolved_packages = {}
    # map of (name, version, platform) -> CIPDSpec
    self._built_packages = {}

  def _resolve_for(self, pkgname, platform):
    key = (pkgname, platform)
    if key not in self._resolved_packages:
      print  "resolving", key
      base_path, orig_spec = self._loaded_specs[pkgname]
      spec = spec_pb2.Spec()
      spec.CopyFrom(orig_spec)

      resolved_create = {}

      applied_any = False
      for create_msg in spec.create:
        plat_re = "^(%s)$" % (create_msg.platform_re or '.*')
        if re.match(plat_re, platform):
          if create_msg.unsupported:
            raise UnsupportedPackagePlatform("%s not supported for %s"
                                             % (pkgname, platform))

          # To get the effect of the documented dict.update behavior, round trip
          # through JSONPB. It's a bit dirty, but it works.
          dictified = jsonpb.MessageToDict(
            create_msg, preserving_proto_field_name=True)
          for k, v in dictified.iteritems():
            if isinstance(v, dict):
              resolved_create.setdefault(k, {}).update(v)
            else:
              resolved_create[k] = v

          applied_any = True
      if not applied_any:
        raise UnsupportedPackagePlatform("%s not supported for %s"
                                         % (pkgname, platform))
      # To make this create rule self-consistent instead of just having the last
      # platform_re to be applied.
      resolved_create.pop('platform_re', None)

      # Clear list of create messages, and parse the resolved one into the sole
      # member of the list.
      del spec.create[:]
      jsonpb.ParseDict(resolved_create, spec.create.add())

      # Recursively resolve all deps
      deps = []
      for dep in spec.create[0].build.dep:
        deps.append(self._resolve_for(dep, platform))

      # Recursively resolve all unpinned tools. Pinned tools are always
      # installed from CIPD.
      unpinned_tools = []
      for tool in spec.create[0].build.tool:
        tool_name, tool_version = parse_tool(tool)
        if tool_version == 'latest':
          unpinned_tools.append(self._resolve_for(
            tool_name, tool_platform(self.m, platform, spec)))

      self._resolved_packages[key] = ResolvedSpec(
        self.m, pkgname, platform, base_path, spec, deps, unpinned_tools)

    return self._resolved_packages[key]

  def _build_resolved_spec(self, spec, version):
    """Builds the resolved spec. All dependencies for this spec must already be
    built.

    Returns CIPDSpec for the built package.
    """
    return s0_create.build_resolved_spec(
      self.m, spec, version, self._resolve_for, self._built_packages)

  def load_packages_from_path(self, path, on_duplicate='raise'):
    """Loads all package definitions from the given path.

    Args:
      * path (Path) - A path to a directory full of package definitions. Each
        package definition is a directory containing at least a 3pp.pb file,
        whose behavior is defined by 3pp.proto.
      * on_duplicate ('raise'|'ignore') - Defines what this function should do
        in the event that it's instructed to load a duplicate package name. If
        this is 'raise' (the default), it will raise
        a DuplicatePackage exception.

    Returns a set(str) containing the names of the packages which were loaded.
    """
    known_package_specs = self.m.file.glob_paths(
      'find package specs', path,
      self.m.path.join('*', '3pp.pb'),
      test_data=[
        self.resource('python', '3pp.pb'),
        self.resource('curl', '3pp.pb'),
      ])

    discovered = set()

    with self.m.step.nest('load package specs'):
      for spec in known_package_specs:
        pkg = spec.pieces[-2]  # ../../<name>/3pp.pb
        if pkg in self._loaded_specs:
          if on_duplicate == 'raise':
            raise DuplicatePackage(pkg)
          else:
            continue

        data = self.m.file.read_text('read %r' % pkg, spec)
        if not data:
          self.m.step.active_result.presentation.status = self.m.step.FAILURE
          raise self.m.step.StepFailure('Bad spec PB for %r' % pkg)

        try:
          self._loaded_specs[pkg] = (path, textpb.Merge(data, spec_pb2.Spec()))
        except Exception as ex:
          raise Exception('While adding %r: %r' % (pkg, str(ex)))
        discovered.add(pkg)

    return discovered

  def ensure_uploaded(self, packages, platform):
    """

    Returns list[tuple[cipd_pkg, cipd_version]]
    """
    build_plan = []
    if not packages:
      packages = [
        {'name': name, 'version': 'latest'}
        for name in self._loaded_specs.keys()]
    for pkg in packages:
      build_plan.append((
        self._resolve_for(unicode(pkg['name']), platform),
        unicode(pkg['version'])
      ))
    build_plan.sort()

    ret = []
    for spec, version in build_plan:
      ret.append(self._build_resolved_spec(spec, version))
