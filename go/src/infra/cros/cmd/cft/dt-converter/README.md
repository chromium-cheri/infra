# dt-converter

A command-line tool for data conversion.

## Description

The `dt-converter` tool is a command-line utility that facilitates data conversion between different formats. It supports specifying units, LSNexuses, and modes for the conversion process.

## Supported Commands

### `help`

Prints a list of supported commands and their descriptions.

**Usage:**

```bash
dt-converter help
```

### `run`

Executes the data conversion with the specified parameters.

**Usage:**

```bash
dt-converter run -unit <unit1> -mode <mode1> [-lsnexus <lsnexus1>]
```

**Options:**

*   `-unit` (required): A list of unit names. Can be specified multiple times.
*   `-mode` (required): A list of conversion modes. Can be specified multiple times.
*   `-lsnexus` (optional): A list of LSNexus names. Can be specified multiple times.

**Example:**

```bash
dt-converter run -unit unit1 -unit unit2 -lsnexus lsnexus1 -lsnexus lsnexus2 -mode tf -mode mh
```

## File Structure

The project has the following file structure:

```
dt-converter/
├── .gitignore
├── main.go
├── Makefile
├── OWNERS
└── internal/
    ├── converter/
    │   └── converter.go: Implements the data conversion logic.
    ├── parser/
    │   └── parser.go: Parses command-line arguments.
    └── runner/
        └── runner.go: Defines the Runner interface and implementations.
```

*   `main.go`: The entry point of the application.
*   `Makefile`: Contains build and test commands.
*   `OWNERS`: Specifies the owners of the project.
*   `internal/`: Contains the internal packages of the application.
*   `internal/converter/converter.go`: Implements the data conversion logic.
*   `internal/parser/parser.go`: Parses command-line arguments.
*   `internal/runner/runner.go`: Defines the `Runner` interface and implementations for different commands.
