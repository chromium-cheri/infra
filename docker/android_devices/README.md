The files here are used to build a docker image suitable for sandboxing a USB
device into its own execution environment, in which a swarming bot is running.
More information is at [go/one-device-swarming](http://go/one-device-swarming)

Building the docker image
--------------------------
The `build.sh` script will create a local image named `android_docker` tagged
with the date and time of creation. The image itself is simply an Ubuntu
flavor (xenial as of writing this) with a number of packages and utilities
installed, mainly via chromium's [install_build_deps.sh](https://chromium.googlesource.com/chromium/src/+/master/build/install-build-deps.sh).
When launched as a container, this image is configured to run the
`start_swarm_bot.sh` script here which fetches and runs the bot code of the
swarming server pointed to by the `$SWARM_URL` env var.

### Bumping src-rev for install-build-deps.sh
Many of the packages and dependencies needed to build and test chromium can be
installed via the [install_build_deps.sh](https://chromium.googlesource.com/chromium/src/+/master/build/install-build-deps.sh)
script in src. If the image is missing a dependency, chances are its src pin is
out of date. To update it, simply change the pin located
[here](https://cs.chromium.org/chromium/infra/docker/android_devices/Dockerfile?rcl=ca6275d670533aaf5303bd2c785cb7366fbe3193&l=4)
and rebuild.

### Shutting container down from within
Because a swarming bot may trigger a reboot of the bot at any time (see
[docs](https://cs.chromium.org/chromium/infra/luci/appengine/swarming/doc/Magic-Values.md?rcl=8b90cdd97f8f088bcba2fa376ce49d9863b48902&l=65)),
it should also be able to shut its container down from within. By conventional
means, that's impossible; a container has no access to the docker engine
running outside of it. Nor can it run many of the utilities in `/sbin/` since
the hardware layer of the machine is not available to the container. However,
because a swarming bot uses the `/sbin/shutdown` executable to reboot, this
file is replaced with our own bash script here (`shutdown.sh`) that simply
sends SIGUSR1 to `init` (pid 1). For a container, `init` is whatever
command the container was configured to run (as opposed to actual `/sbin/init`).
On our case, this is `start_swarm_bot.sh`, which conveniently traps SIGUSR1 at
the very beginning and exits upon catching it. Consequently, running
`/sbin/shutdown` from within a container will cause the container to shutdown.


Deploying the docker image
--------------------------
TODO(bpastene): Write this.

Launching the containers
------------------------
TODO(bpastene): Write this.
