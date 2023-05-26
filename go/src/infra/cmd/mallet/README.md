# Mallet command line tool

This is a tool for running ad hoc maintenance tasks
that bypasses the ordinary infrastructure.

## Requirements
You should have go installed
See [go env setup]

## Make and build
Run the following commands:
```
go mod tidy
go build
```

## Example use of mallet: Running auto-repair from local code
go run main.go local -dev-jump-host [ip address of dut]

## Modifying Config
Note: While local data read is not supported, we are manually modifying the
following file:
`go/src/infra/cros/recovery/internal/localtlw/dutinfo/dutinfo.go`

[go env setup]: https://g3doc.corp.google.com/company/teams/chrome/ops/fleet/software/onboarding/creating-work-env.md
