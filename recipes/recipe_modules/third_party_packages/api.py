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
patterns are skipped. Each section is applied with a simple dict.update.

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
from .resolved_spec import ResolvedSpec, parse_tool
from .exceptions import DuplicatePackage, UnsupportedPackagePlatform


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
          resolved_create.update(jsonpb.MessageToDict(
            create_msg, preserving_proto_field_name=True))

          applied_any = True
      if not applied_any:
        raise UnsupportedPackagePlatform("%s not supported for %s"
                                         % (pkgname, platform))

      # Clear list of create messages, and parse the resolved one into the sole
      # member of the list.
      del spec.create[:]
      jsonpb.ParseDict(resolved_create, spec.create.add())

      # Recursively resolve all deps
      deps = []
      for dep in spec.create.dep:
        deps.append(self._resolve_for(dep, platform))

      # Recursively resolve all unpinned tools. Pinned tools are always
      # installed from CIPD.
      unpinned_tools = []
      for tool in spec.create.tool:
        tool_name, tool_version = parse_tool(tool)
        if tool_version == 'latest':
          unpinned_tools.append(self._resolve_for(
            tool_name, spec.tool_platform))

      self._resolved_packages[key] = ResolvedSpec(
        self.m, pkgname, platform, base_path, spec, deps, unpinned_tools)

    return self._resolved_packages[key]

  def _do_checkout(self, workdir, spec, version):
    source_name, s, pb = spec.source

    checkout_dir = workdir.checkout
    if pb.subdir:
      checkout_dir = checkout_dir.join(*('/'.split(pb.subdir)))

    self.m.file.ensure_directory(
      'mkdir -p [workdir]/checkout/%s' % (pb.subdir,), checkout_dir)

    if source_name == 'git':
      tag_pattern = s.tag_pattern or '%s'
      tag_name = tag_pattern % (s.tag_join.join(version.split('.')),)
      tag = 'refs/tags/%s' % (tag_name,)
      self.m.git.checkout(s.repo, tag, checkout_dir)

      if s.patch_dir:
        self.m.git('-C', checkout_dir, 'am', *[
          spec.host_dir.join(*(patch_dir.split('/')))
          for patch_dir in s.patch_dir
        ])

    elif source_name == 'cipd_tar':
      assert version == 'implied', (
        'Attempted to checkout cipd_tar for version %r. Only "implied" is '
        'currently supported') % version

      tmpdir = self.m.path.mkdtemp()
      self.m.cipd.ensure(
        tmpdir,
        self.m.cipd.EnsureFile().
          add_package(s.pkg, s.version))

    elif source_name == 'script':
      # version is already in env as $3PP_VERSION
      self._run_script(
        spec.host_dir.join(s.name), 'checkout', checkout_dir)

    else:
      assert False, 'Unknown source type %r' % (source_name,)

    if pb.unpack_archive:
      with self.m.step.nest('unpack_archive'):
        paths = self.m.file.glob_paths(
          'find archive to unpack', checkout_dir, '*.*')
        assert len(paths) == 1, (
          'unpack_archive==true - expected single archive file')

        archive = paths[0]
        archive_name = paths.pieces[-1]
        self.m.step.presentation.step_text = 'found %r' % (archive_name,)

        tmpdir = self.m.path.mkdtemp()
        self.m.file.move('mv %r [tmpdir]' % archive_name, archive,
                         tmpdir.join(archive_name))

        # blow away any other files (e.g. .git)
        self.m.file.rmtree('rm -rf [checkout_dir]', checkout_dir)

        self.m.archive.extract('extracting [tmpdir]/%s' % archive_name,
                               tmpdir.join(archive_name),
                               checkout_dir)

  def _ensure_installed(self, root, cipd_pkgs):
    """Ensures the series of CIPDSpec's are installed at `root`.

    This always installs using cipd pkg-deploy instead of ensure so that
    built-but-not-uploaded packages can be used when doing a dry run.

    TODO: once `cipd ensure` supports local package installation, switch to
    that.

    Args:
      * root (str) - The Path to where we want stuff installed
      * cipd_pkgs (list[CIPDSpec]) - The packages we want installed
    """
    for pkg in cipd_pkgs:
      pkg.deploy(root)

  def _prep_checkout(self, workdir, spec, version):
    if spec.unpinned_tools or spec.pinned_tool_info:
      with self.m.step.nest('installing tools'):
        # ensure all our dependencies are built (should be handled by
        # ensure_uploaded, but just in case).
        self._ensure_installed(workdir.tools_prefix, [
          self._build_resolved_spec(tool, 'latest')
          for tool in spec.unpinned_tools
        ] + [
          self._resolve_for(tool, spec.tool_platform).cipd_spec(version)
          for tool, version in spec.pinned_tool_info
        ])

    if spec.dep:
      with self.m.step.nest('installing deps'):
        self._ensure_installed(workdir.deps_prefix, [
          self._build_resolved_spec(dep, 'implied')
          for dep in spec.dep
        ])

    self._do_checkout(workdir, spec, version)

    # Copy all package definition stuff into the checkout
    self.m.file.copytree(
      'copy package definition',
      spec.base_path,
      workdir.script_dir_base)

  def _resolve_latest(self, spec):
    """Resolves the latest available version given a ResolvedSpec.

    This usually involves doing network operations, depending on the `source`
    type of the ResolvedSpec.

    Args:
      spec (ResolvedSpec) - The spec to resolve.

    Returns (str) the symver for the latest version of this package, e.g.
    '1.2.3'. This should always use '.' as the digit separator.
    """
    source, s, _ = spec.source
    if source == 'git':
      tag_re = re.escape(s.tag_pattern if s.tag_pattern else '%s')
      tag_re = '^%s$' % (tag_re.replace('\\%s', '(.*)'),)
      rx = re.compile(tag_re)

      step = self.m.git(
        'ls-remote', '-t', s.repo, stdout=self.m.raw_io.output())
      highest = None
      for line in step.stdout.splitlines():
        _hash, ref = line.split('\t')
        if ref.startswith('refs/tags/'):
          tag = ref[len('refs/tags/'):]
          m = rx.match(tag)
          if m:
            v_str = m.group(1)
            if s.version_join:
              v_str = '.'.join(v_str.split(s.version_join))

            v = parse_version(v_str)
            if highest is None or v > highest:
              highest = v
      version = str(highest)

    elif source == 'script':
      version = self._run_script(
        spec.host_dir.join(s.name), 'latest',
        stdout=self.m.raw_io.output()).raw_io.output

    else:
      assert False, '"latest" version resolution not defined for %r' % source

    self.m.step.active_result.presentation.step_text = (
      'resolved version: %s' % (version,))
    return version

  def _run_installation(self, workdir, spec):
    """
    Returns Path of installed prefix, ready to be packaged.
    """
    my_args = [workdir.output_prefix, workdir.deps_prefix]
    if spec.create.build.install:
      script = spec.create.build.install[0]
      rest = spec.create.build.install[1:] + my_args
    else:
      script = "install.sh"
      rest = my_args

    env_prefixes=env_prefixes={'PATH': [workdir.tools_prefix]}
    with self.m.context(cwd=workdir.checkout, env_prefixes=env_prefixes):
      # TODO(iannucci): Actually just build toolchains (in 3pp) to run natively
      # on all the different platforms, instead of relying on dockcross.
      # TODO(iannucci): Add options to configure toolchain in 3pp.pb, e.g. to
      # use clang instead of doccross, etc.
      if spec.platform.startswith('linux-'):
        # dockerbuild platform names are different from CIPD's name for them.
        dockerbuild_platform = {
          'linux-armv6l': 'linux-armv6',
          'linux-armv64': 'linux-armv64',
          'linux-mips32': 'linux-mipsel',
          'linux-mips64': 'linux-mips64',
          'linux-amd64': 'manylinux-x64',
          'linux-386': 'manylinux-x86',
        }[spec.platform]

        interpreter = {
          'py': 'python',
          'sh': 'bash',
        }[script.rsplit('.', 1)[-1]]

        cmd = [
          'infra.tools.dockerbuild', 'run', '--platform', dockerbuild_platform,
          '--', interpreter, workdir.script_dir(spec.name).join(script),
        ] + rest

        self.m.python('do install', self.package_repo_resource('run.py'), cmd)
        return

      if spec.platform.startswith('mac-'):
        ctx = self.m.osx_sdk('mac')
      elif spec.platform.startswith('windows-'):
        ctx = self.m.windows_sdk()
      else:
        assert False, (
          'Do not know which toolchain to use for %r' % (spec.platform,))

      with ctx:
        self._run_script(spec.guest_dir(workdir).join(script), *rest)

  def _run_test(self, workdir, spec, cipd_spec):
    script = spec.create.verify.test[0]
    rest = spec.create.verify.test[1:] + [cipd_spec.local_pkg_path]
    self._run_script(spec.guest_dir(workdir).join(script), *rest)

  def _build_resolved_spec(self, spec, version):
    """Builds the resolved spec. All dependencies for this spec must already be
    built.

    Returns CIPDSpec for the built package.
    """
    keys = [(spec.name, version, spec.platform)]
    if keys[0] in self._built_packages:
      return self._built_packages[keys[0]]

    with self.m.step.nest('building %s' % (spec.name.encode('utf-8'),)):
      env = {
        '3PP_PLATFORM': spec.platform,
        '3PP_PACKAGE_NAME': spec.name,
      }
      if spec.create.patch_version:
        env['3PP_PATCH_VERSION'] = spec.create.patch_version

      with self.m.context(env=env):
        # Resolve 'latest' versions
        is_latest = version == 'latest'
        if is_latest:
          version = self._resolve_latest(spec)
          keys.append((spec.name, version, spec.platform))
          if keys[1] in self._built_packages:
            ret = self._built_packages[keys[1]]
            self._built_packages[keys[0]] = ret
            return ret

        # See if the specific version is uploaded
        cipd_spec = spec.cipd_spec(version)
        if cipd_spec.check():
          for k in keys:
            self._built_packages[k] = cipd_spec
          return cipd_spec

        ### OK, we need to actually build this
        workdir = Workdir(self.m, spec, version)
        with self.m.context(env={'3PP_VERSION': version}):
          self.m.file.ensure_directory('mkdir -p [workdir]', workdir.base)

          with self.m.step.nest('prep checkout'):
            self._prep_checkout(workdir, spec, version)

          if spec.create.install:
            with self.m.step.nest('run installation'):
              self._run_installation(workdir, spec)
            installed_prefix = workdir.output_prefix
          else:
            installed_prefix = workdir.checkout

          cipd_spec.build(installed_prefix,
                          spec_pb2.Spec.PackageCipd.InstallMode.Name(
                            spec.create.package_cipd.install_mode),
                          spec.package_cipd.version_file)

          if spec.create.test:
            with self.m.step.nest('run test'):
              self._run_test(workdir, spec, cipd_spec)

          if not self.runtime.is_experimental:
            with self.m.step.nest('do upload'):
              cipd_spec.ensure_uploaded(is_latest)

          for k in keys:
            self._built_packages[k] = cipd_spec

          return cipd_spec


  def _run_script(self, *args, **kwargs):
    script_name = args[0].pieces[-1]
    step_name = ' '.join([script_name]+list(args[1:]))

    if script_name.endswith('.sh'):
      cmd = ['bash'] + list(args)

      # On windows, we use the bash.exe that ships with git-for-windows,
      # cheating a bit by injecting a `git-bash` script into $PATH, and then
      # running the desired script with `git bash` instead of `bash`.
      env_prefixes={}
      if self.m.platform.is_win:
        env_prefixes['PATH'] = [self.resource('win_support')]
        cmd = ['git'] + cmd

      with self.m.context(env_prefixes=env_prefixes):
        return self.m.step(step_name, cmd, **kwargs)

    elif script_name.endswith('.py'):
      return self.m.python(step_name, cmd, **kwargs)

    else:
      assert False, 'scriptname must end with either ".sh" or ".py"'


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

        self._loaded_specs[pkg] = (path, textpb.Merge(data, spec_pb2.Spec()))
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
