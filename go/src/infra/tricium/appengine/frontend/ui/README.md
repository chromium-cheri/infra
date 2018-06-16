# tricium/appengine/frontend/ui

This directory contains code for the web UI for
the Tricium service.

## Development

### Running the tests

Run `make test` to run the tests from the command line.

### Building

The frontend elements can be compiled together into a single
file for faster loading by using `vulcanize`. This can be done
with `make build`.

### Linting

Run `make lint`. Changes should be "lint clean".
