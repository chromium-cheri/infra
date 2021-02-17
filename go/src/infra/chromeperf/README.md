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

* Set GOPATH environment variable to the root of Go code in the infra project, e.g.:

     $ GOPATH+=:/path/to/chrome_infra/infra/go

(You probably want to put that into your .bashrc)

* Download dependencies, e.g. with `go get`:

      $ cd /path/to/chrome_infra/infra/go/src/infra/chromeperf
		$ go get -t ./...

* Double-check that everything compiles:

      $ make all
      $ make test
