# Welcome to LUCI!

<!-- This document is linked from "LUCI" chip in Gerrit-Buildbucket integration.
https://chromium.googlesource.com/infra/gerrit-plugins/buildbucket/+/master/src/main/resources/static/cr-build-block.html
For some users, this is the very first LUCI documentation they see.
-->

LUCI is a replacement for Buildbot that runs primarily on
the Google Cloud Platform and is designed to scale well for large projects.

## Current Status

LUCI is the CI system for the Chromium project.

All Chromium developers should already be using the LUCI UI
([ci.chromium.org](https://ci.chromium.org)). The views will continue to look the
same once LUCI builders are switched to production. Sheriff-O-Matic,
Gatekeeper, and Findit build integrations will all work as intended. The
main differences to expect are:
