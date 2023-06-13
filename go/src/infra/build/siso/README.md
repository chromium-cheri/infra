# Siso

Siso is an experimental build tool that aims to significantly speed up
Chromium's build, developed by the Chrome Browser Build team at Google Tokyo.

* It is a drop-in replacement for Ninja, which means it can be easily used
  instead of Ninja without requiring a migration or change in developer's
  workflows.
* It runs build actions on RBE natively, and falls back to local execution as
  required. In addition to its built-in support for RBE, Siso integrates well
  with existing remote execution wrappers such as Goma client or reclient.
* It supports detecting missing dependencies by running build actions under
  strace or similar sandboxing mechanisms.
* It is efficient and minimizes resource consumption by avoiding bottlenecks
  such as process invocations, stat, disk and network I/O as much as possible.
* It collects detailed performance metrics for each action during a build and
  allows to analyze them locally or using Google Cloud Trace and Google Cloud
  Profiler.

All Chromium developers are invited to try using Siso for building Chromium.
Please check [go/chrome-build-dogfood](http://go/chrome-build-dogfood) for more
information and [go/siso-faq](http://go/siso-faq) for frequently asked questions
about Siso.

## How to build Chromium using Siso

### Build Chromium using local execution

Siso is optimized for remote execution, but it can also be used to run fully
local builds.

#### Preparations

Add `"checkout_siso": True` to your `.gclient` file to make sure that Siso is
checked out when you sync Chromium.

By default, this will pick a version of Siso that we feel is reasonably stable
to use by early adopters. If you want to run Siso built from HEAD,
add `"siso_version": "latest"`.

Chromium's configuration by default tries to use RBE for remote execution by
generating a `build/config/siso/.sisoenv` config file that points to Google's
RBE instance.

To use local execution instead you have to add `"rbe_instance": ""` to
your `.gclient` file.

#### Example

```
solutions = [
  {
    "name": "src",
    "url": "https://chromium.googlesource.com/chromium/src.git",
    "managed": False,
    "custom_deps": {},
    "custom_vars": {
      "checkout_siso": True,
      "rbe_instance": "",
      "siso_version": "latest",
    },
  },
]
```

#### Build Chromium using Siso with local execution

Now you can run `gn gen` and `siso ninja` (instead of `ninja`) as usual.

```shell
cd ~/chromium/src
gn gen out/local
siso ninja -C out/local chrome
```

### Build Chromium using remote execution

**Note: These instructions will currently only work for Googlers.**

We are working on making the configuration files and Docker containers required
by Chromium's build publicly available. We are also interested in feedback
whether Siso works with other REAPI backends.

#### Preparations

Add `"download_remoteexec_cfg": True` to the `custom_vars` in your `.gclient`
file to make sure that the reproxy configuration files are generated when you
sync Chromium.

Set the `"rbe_instance"` variable in your `.gclient` file to the name of your
RBE instance, or remove it completely to use our default instance running on
Google Cloud.

Ensure you're logged in via `cipd auth-login`, `gcloud auth login` and then
run `gclient sync`.

Ensure that `build/config/siso/.sisoenv` now contains the correct configuration
for your RBE instance.

#### Build Chromium using Siso with reproxy

Siso integrates well with reclient / reproxy, which is a client for the REAPI
protocol developed by Google's RBE team. This is the method that we intend to
officially support for building Chromium using Siso.

```shell
cd ~/chromium/src
gn gen out/siso --args="use_remoteexec=true"
# autosiso is a wrapper script in depot_tools that handles launching &
# stopping reproxy automatically as required.
autosiso -C out/siso chrome
```

#### Build Chromium using Siso's experimental built-in RBE client

Siso has an experimental built-in RBE client that we developed during the
initial prototype phase. This is an unsupported mode of operation and we only
document it here for completeness.

We use it to experiment with new ideas and features that are not yet supported
by reproxy, before contributing them back to reproxy.

**Reminder:** Ensure that `build/config/siso/.sisoenv` contains the correct
configuration for your RBE instance. If the file is empty, Siso will use local
execution instead.

```shell
cd ~/chromium/src
# Note that you should *not* use `use_remoteexec=true` here when using
# the built-in RBE client, because that argument triggers the logic for
# using reproxy.
gn gen out/siso
siso login
siso -C out/siso chrome
```

### Experimental features

At any given time, there might be experimental features that are not yet ready
for production use. These can change or go away at any time, so you should not
rely on their behavior or existence. You can enable them by setting the
environment variable `SISO_EXPERIMENTS` to a comma-separated list of experiment
names.

These are the currently known experiments:

* `fail-on-stdouterr`: Fails the build if an action writes to stdout or stderr.
* `file-access-trace`: Runs actions under strace to detect missing dependencies.
* `gvisor`: Force remote actions to run under gVisor.
* `ignore-missing-local-inputs`: Ignores missing local inputs when running
  actions remotely.
* `keep-going-handle-error`: Allows to continue building even if an action
  fails.
* `keep-going-impure`: Allows to continue building even if an impure action
  fails.
* `no-fallback`: Disables fallback to local execution if remote execution fails.
* `no-fast-deps-fallback`: Disables fallback to fast dependencies if slow
  dependencies are missing.
* `no-scandeps`: Disables the new built-in C++ include scanner and uses the
  previous `clang -M`
  based approach.
* `use-reproxy`: Use reproxy to run remote actions instead of the built-in RBE
  client. This uses an efficient gRPC protocol to communicate with reproxy
  instead of spawning rewrapper processes for each action.

## Development

Please check [go/siso-development](http://go/siso-development).
