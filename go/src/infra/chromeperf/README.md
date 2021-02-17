# Chromeperf Services

This directory contains source code for all new services for the Chromeperf
project. This will include:

-   Microservices for the Pinpoint project.
-   Microservices for the Chromeperf Dashboard.

Code for existing services for the Chromeperf project are currently hosted in
the
[catapult](https://source.chromium.org/chromium/chromium/src/+/master:third_party/catapult/)
repository.

## Onboarding Steps

There are some manual steps to take in order to set up your workstation to compile pinpoint:

* Install cproto:

      $ sudo apt-get install cproto

* Set up GOPATH: `/path/to/chrome_infra/infra/go` needs to be in your GOPATH
  (which is a colon-separated list, like PATH), but you should also have a
  different "local" directory for dependencies which are not checked into the
  infra source tree. If you don't know what GOPATH is, then just execute this
  command (and put it into your .bashrc):

      $ export GOPATH=~/local_gopath:/path/to/chrome_infra/infra/go

* Download dependencies, e.g. with `go get`:

      $ cd /path/to/chrome_infra/infra/go/src/infra/chromeperf
      $ go get -t ./...

* Double-check that everything compiles:

      $ make all
      $ make test
