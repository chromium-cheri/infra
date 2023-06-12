# Siso

Siso is an experimental build tool that aims to significantly speed up
Chromium's build, developed by the Chrome Browser Build team at Google Tokyo.

* It is a drop-in replacement for Ninja, which means it can be easily used
  instead of Ninja without requiring a migration or change in developer's
  workflows.
* It runs build actions on RBE natively, and falls back to local execution as required. In addition to its built-in support for RBE, Siso integrates well with existing remote execution wrappers such as Goma client or reclient.
* It supports detecting missing dependencies by running build actions under strace or similar sandboxing mechanisms.
* It is efficient and minimizes resource consumption by avoiding bottlenecks such as process invocations, stat, disk and network I/O as much as possible.
* It collects detailed performance metrics for each action during a build and allows to
  analyze them locally or using Google Cloud Trace and Google Cloud Profiler.

All Chromium developers are invited to try using Siso for building Chromium.
Please check [go/chrome-build-dogfood](http://go/chrome-build-dogfood) for more information and [go/siso-faq](http://go/siso-faq) for frequently asked questions about Siso.

## Usage

### Build Chromium using reclient
```shell
cd ~/chromium/src
gn gen out/siso --args="use_remoteexec=true"
# autosiso is a wrapper script in depot_tools that handles launching /
# stopping reproxy automatically.
autosiso -C out/siso chrome
```

### Build Chromium using native built-in RBE client.
```shell
# Set your Google Cloud project that contains your RBE instance.
export SISO_PROJECT="my-cloud-project"

# Siso uses Google's RBE service by default, but you can manually specify
# the RBE instance and address to use. We haven't tested Siso with other
# RBE providers - let us know whether it works and please send us patches
# if it doesn't. :)
#export SISO_REAPI_INSTANCE="example_instance"
#export SISO_REAPI_ADDRESS="reapi.example.com:443"

cd ~/chromium/src
gn gen out/siso
siso login
siso -C out/siso chrome
```

### Experimental features

At any given time, there might be experimental features that are not yet
ready for production use. You can enable them by setting the environment
variable `SISO_EXPERIMENTS` to a comma-separated list of experiment names.

Currently known experiments:

* `fail-on-stdouterr`: Fails the build if an action writes to stdout or stderr.
* `file-access-trace`: Runs actions under strace to detect missing dependencies.
* `gvisor`: Force remote actions to run under gVisor.
* `ignore-missing-local-inputs`: Ignores missing local inputs when running actions remotely.
* `keep-going-handle-error`: Allows to continue building even if an action fails.
* `keep-going-impure`: Allows to continue building even if an impure action fails.
* `no-fallback`: Disables fallback to local execution if remote execution fails.
* `no-fast-deps-fallback`: Disables fallback to fast dependencies if slow dependencies are missing.
* `no-scandeps`: Disables the new built-in C++ include scanner and uses the previous `clang -M` based approach.
* `use-reproxy`: Use reproxy to run remote actions instead of the built-in RBE client. This uses an efficient gRPC protocol to communicate with reproxy instead of spawning rewrapper processes for each action.

## Development

Please check [go/siso-development](http://go/siso-development).
