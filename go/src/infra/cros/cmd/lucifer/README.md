# Lucifer

[TOC]

Chromium OS test running infrastructure.

## Overview

The project provides multiple binaries.

`lucifer_run_job` and `lucifer_admin_task` are the main Lucifer
binaries.  They run a test job and admin task, respectively.  They are
intended to be run by a parent wrapper process.  The commands print
status update events to stdout, and the calling process should perform
the necessary updates for the scheduling system in use (e.g. Autotest
or Swarming).

`skylab_swarming_worker` is such a wrapper for Swarming.

## Development

See [Go in Chromium OS].  Development should be done in the chroot to
ensure the right version of Go and dependencies are used.

[Go in Chromium OS]: http://www.chromium.org/chromium-os/developer-guide/go-in-chromium-os

To install dependencies, run in the chroot:

    sudo emerge -o lucifer
