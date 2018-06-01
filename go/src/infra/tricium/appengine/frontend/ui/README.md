# tricium/appengine/frontend/ui

This directory contains code for the web UI for
the Tricium service.

## Directory contents

 - `elements`: Tricium-specific custom elements.
 - `bower.json`: Specifies bower dependencies, which include the
   custom elements required for the UI and for testing.
 - `package.json`: Describes the node dependency requirements
   for development, such as wct and vulcanize.
 - `package-lock.json`: Describes the actual node packages that
   were fetched. This file can be checked into source control
   and will change when the actual versions of dependencies
   used change.
 - `wct.conf.json`: Sets how web-component-tester should run.
 - `.eslintrc`: Sets which rules should be checked when linting
   JavaScript.
 - `index.html`: The single HTML template for the frontend,
   which loads the vulcanized tricium-app element, which contains
   the UI.

## Development

### Running the tests

The unit tests for the frontend UI elements are run via `wct`.
`polymer test` is an alternate way to run the same tests.

### Building

The frontend elements can be compiled together into a single
file for faster loading by using `vulcanize`. This can be done
with `make build`.

### Linting

When making changes, check whether the code is consistent with
style guidelines by running `polymer lint` (in this directory)
and `eslint <files>`.
