# ChromeOS Skylab Admin

[TOC]

## Overview

Chrome OS Skylab Admin is a golang cloud appengine app that manages lab device configuration state (used for scheduling/administration) and attempts to automatically repair/recover devices that are in a bad state.

The skylab tool is used to add/update static lab configuration via this service,
which is accessible to the DUT Bots via this service (e.g. servo port).  Additionally, DUTs Bots automatically scan runtime detectable configuration, which is also reported to this service.

Currently, the config is backed by the Skylab inventory
[repo](https://chrome-internal.googlesource.com/chromeos/infra_internal/skylab_inventory/#)
and cached/served from
[Datastore](https://pantheon.corp.google.com/datastore/entities;kind=cachedInventoryDut;ns=__$DEFAULT$__/query/kind?project=chromeos-skylab-bot-fleet).

However, this service is currently transitioning to source device config from
the master config
[repo](https://chrome-internal.googlesource.com/chromeos/infra/config/+/refs/heads/master/deviceconfig/)
and only store lab-specific config (e.g. rack, hostname, etc...) in Datastore.

## Code/Development Setup

For initial setup, follow the procedures [Chrome Infra go procedures](https://chromium.googlesource.com/infra/infra/+/refs/heads/master/go/README.md)

All commands are relative to the infra checkout from 'fetch infra'.

For environment setup, run:

 1. cd infra/go && eval `./env.py`

## Application Environments

 * Production - [cloud project](https://pantheon.corp.google.com/home/dashboard?project=chromeos-skylab-bot-fleet)
 * Staging - [cloud project](https://pantheon.corp.google.com/home/dashboard?project=skylab-staging-bot-fleet)
 * Local - 'cd go/src/infra/appengine/crosskylabadmin && make dev'

## Test

 * Unit testing - 'make test'
 * Functional/integration testing - No automated testing

## Release

All release operations are fronted through make (see project Makefile).

To release production, run:

 * make up-prod
 * make switch-prod

