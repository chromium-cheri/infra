# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Allows uniform cross-compiliation, version tracking and archival for
third-party software packages (libs+tools) for distribution via CIPD.

#### Third Party Packages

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

##### Cross Compilation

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

##### Versions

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


##### Dependencies

Dependencies are very simple in 3pp; since everything here is built statically,
you need to list the full set of transitive dependencies in your 3pp.json file
for the target you're building, so that your install script will get the
prefixes to all the libraries and headers that your program depends on.

The 3pp recipe will raise an error if you depend on something which has
a dependency that's not listed in your package's 'deps' line.

##### Package format + spec (3pp.json)

Each folder here contains an instruction manifest (3pp.json), as well as
scripts, patches and/or utility tools to build the software from source.

The spec is a JSON document specified by the [spec.proto] schema. The schema
isn't used by the recipe, just to specify and document the format of 3pp.json.

The manifest is broken up into two main sections, "create" and "upload".

[spec.proto]: /recipes/recipe_modules/third_party_packages/spec.proto

##### Create

Create is a list of instructions on how to fetch+build+test the package.  Each
instruction block contains a "match" field which works as a regex on the
${platform} value. All matching patterns apply in order, and non-matching
patterns are skipped. Each section is applied with a simple dict.update.

Once all the create instructions are merged (see schema for all keys that can be
present), the actual creation takes place.

Note that "source" and "install" are REQUIRED in the final merged instruction
set. All other fields are optional.

###### Source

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

###### Install

Installation occurs by invoking the script indicated by the 'install' field
(with the appropriate interpreter, depending on the file extension) like:

    bash install.sh "$install_args[*]" "$PREFIX" "$DEPS_PREFIX"

Where:

  * The current working directory is the base of the source checkout.
  * `$install_args` are any additional arguments specified in the 3pp.json file
  * `$PREFIX` is the directory which the script should install everything to;
    this directory will be archived into CIPD verbatim.
  * `$DEPS_PREFIX` is the path to a prefix directory containing the union of all
    of your packages' transitive deps. For example, all of the headers of your
    deps are located at `$DEPS_PREFIX/include`. This directory also contains
    all of the tools you depend on (and $DEPS_PREFIX/bin is automatically put
    into $PATH).

###### Test

After the package is built it can be optionally tested. Your test script will
get the path to the generated-but-not-yet-uploaded cipd package file and it can
do whatever testing it needs to it (exiting non-zero if something is wrong). You
can use `cipd pkg-deploy /path/to/cipd.pkg -root /path/to/extract/dir` to deploy
it locally.

###### Upload

Once the test comes back positive, the cipd package will be uploaded to cipd and
registered with the prefix indicated in your 3pp.json file. The upload path is
constructed as:

    <prefix>/<pkg_name>/${platform}

So for example with the prefix `infra`, `bzip2` on linux-amd64 would be uploaded
to `infra/bzip2/linux-amd64` and tagged with the version that was built (e.g.
`version:1.2.3`).
"""


from google.protobuf import json_format as jsonpb

from recipe_engine import recipe_api

from . import spec_pb2


class ThirdPartyPackagesApi(recipe_api.RecipeApi):
  class DuplicatePackageException(Exception):
    pass

  def __init__(self):
    super(ThirdPartyPackagesApi, self).__init__()
    self._loaded_specs = {}  # map of name -> (path, spec_pb2.Spec)

  def load_packages_from_path(self, path, on_duplicate='raise'):
    """Loads all package definitions from the given path.

    Args:
      * path (Path) - A path to a directory full of package definitions. Each
        package definition is a directory containing at least a 3pp.json file,
        whose behavior is defined by 3pp.proto.
      * on_duplicate ('raise'|'ignore') - Defines what this function should do
        in the event that it's instructed to load a duplicate package name. If
        this is 'raise' (the default), it will raise
        a DuplicatePackageException.
    """
    known_package_specs = self.m.file.glob_paths(
      'find package specs', path,
      self.m.path.join('*', '3pp.json'),
      test_data=[
        self.resource('python', '3pp.json'),
        self.resource('curl', '3pp.json'),
      ])

    with self.m.context.nest('load package specs'):
      for spec in known_package_specs:
        pkg = spec.pieces[-2]  # ../../<name>/3pp.json
        if pkg in self._loaded_specs:
          if on_duplicate == 'raise':
            raise self.DuplicatePackageException(pkg)
          else:
            continue

        data = self.m.file.read_text('read %s' % pkg, spec)
        self._loaded_specs[pkg] = (spec, jsonpb.Parse(data, spec_pb2.Spec()))

  def build(self, pkg, platform=None):
    # check for cross-compilation support of package
    pass
