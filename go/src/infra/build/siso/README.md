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

**Please note that Siso is still work in progress.**

We are currently testing it with a group of Chromium developers at Google to get
early feedback and will send an announcement
to [chromium-dev@chromium.org](https://groups.google.com/a/chromium.org/g/chromium-dev)
as soon as we are ready for external contributors to try it out.

Relatedly, the remote execution service that we are using for Siso is also
currently only available for Googlers, but we hope to be able to offer it to
external contributors soon. Please continue to use Goma in the meantime.

Googlers can find some additional instructions how to report bugs and feedback
at [go/chrome-build-dogfood](https://goto.google.com/chrome-build-dogfood).

## How to build Chromium using Siso

**Note: These instructions will currently only work for Googlers.**

### Preparations

1. Update your `.gclient` file's `custom_vars` with the necessary changes:

    ```
    solutions = [
      {
        "name": "src",
        "url": "https://chromium.googlesource.com/chromium/src.git",
        "managed": False,
        "custom_deps": {},
        "custom_vars": {
          "checkout_siso": True,
          "download_remoteexec_cfg": True,
        },
      },
    ]
    ```

2. Ensure you're logged in to CIPD:

   ```shell
   $ cipd auth-login
   ```

3. [Install the Google Cloud SDK](https://cloud.google.com/sdk/docs/downloads-interactive)
   and login **with your @google.com account**:

   ```shell
   $ gcloud auth login
   ```

4. Sync your client to generate the required config files
   in `buildtools/reclient_cfgs` and `build/config/siso`:

   ```shell
   $ gclient sync
   ```

5. **For Googlers only:** Please opt-in to collecting build performance metrics
   so that we can analyze build logs, identify issues as soon as possible and
   optimize performance:

   ```shell
    $ reclient_metrics.py opt-in
    ```

6. Create a new output folder with your favorite GN args and make sure to
   specify `use_remoteexec=true` instead of ~~use_goma=true~~:

   ```shell
   # Generate a build directory that uses remote execution via RBE.
   $ gn gen out/rbe --args="use_remoteexec=true ..."
   ```

7. Build your code:

   ```shell
   # Build Chromium with Siso.
   $ autosiso -C out/rbe chrome

   # If you want to temporarily switch back to Ninja, you MUST clean the
   # output directory first to avoid build errors, because the incremental
   # state files are not compatible between Siso and Ninja.
   $ gn clean out/rbe
   $ autoninja -C out/rbe chrome
   ```

That's it! Please report back whether it worked and any observations you made.

### Build using local execution

Siso can run builds with local execution as well, but it is not yet optimized
for this use case. For now, we recommend to use Ninja for local builds - but
remember to run `gn clean` first or just use a different output directory to
prevent conflicts and build errors.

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
