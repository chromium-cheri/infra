<!--
Copyright 2024 The Chromium Authors
Use of this source code is governed by a BSD-style license that can be
found in the LICENSE file.
-->

# Kron

Kron is the rewrite of the SuiteScheduler cron scheduling service. It fully
duplicates the core logic that SuiteScheduler provided and added on some extra
layers of debuggability. Configs for this service are still stored in the
infra/config-internal repo where SuiteScheduler originally had stored them.

More information can be found at: go/kron-dd.

## Installation

### CIPD

If you have CIPD set up you can fetch the package from there using:

```bash
cipd install chromiumos/infra/kron/linux-amd64 latest
```

If not you will need to set up CIPD:

```bash
# Create a directory for the CIPD root
mkdir ~/cipd
cd ~/cipd/

# Initialize the CIPD root for package installation
cipd init -force

# Add the export command to your .bashrc
echo "export PATH=\$PATH:$(pwd)" >> ~/.bashrc && source ~/.bashrc

# Install the package
cipd install chromiumos/infra/kron/linux-amd64 latest
```

Once installed use the command by calling:

```bash
kron help
```

### Local

The provided makefile has build instructions for the program. To build the files
locally just run:

```bash
make build
```

This will install the package at the project root and you can run the program
using:

```bash
./kron -help
```

## CLI

SuiteScheduler v1.5 is made as a CLI application. To run the program use one of
the below commands to access the project.

### Commands

#### Configs

```bash
kron configs <flags>
```

The `configs` command is used to search through the SuiteScheduler configs. The
command will take in the user input and will output the configs which match the
criteria. To see all flags, and information about their usage, enter:

```bash
kron help configs
```

### Filters

When ingesting and searching for configs the application defines two types of
filters, top and bottom level filters.

`Top-level` filters define the set of filters that largely define the config
trigger mechanism, e.g. `NEW_BUILD` or `DAILY`. These filters do not care about
the contents of the configs but rather are reducing the domain of configs that
will be sent to the `bottom-level` filters.

`Bottom-level` filters work on the inner contents of the configs, E.g. `name` or
`board`. The bottom level filters will receive its working set from the
top-level filters. This reduces the amount of expensive filtering that is
performed making the CLI run faster when working through large amounts of
configurations.

## Testing

Currently the main function has some integration tests that can be validated by
reading the output. To confirm the correctness of the CTP Requests. The output
given was tossed into a LED test (with the build image information copied over
from a valid CTP run) and verified.

Example run:

<https://chromeos-swarming.appspot.com/task?id=65bf847779131c10>

Original Run:

[go/bbid/8765603166160534657](https://goto2.corp.google.com/bbid/8765603166160534657)
