# Mallet command line tool

This is a tool for running ad hoc maintenance tasks
that bypasses the ordinary infrastructure.

## Requirements
You should have go installed
https://g3doc.corp.google.com/go/g3doc/codelabs/getting-started.md

## Set up PATH to include go
echo export PATH=/usr/lib/google-golang/bin:\$PATH >> ~/.bashrc
source ~/.bashrc & source ~/.bashrc

## make and build
Run the following commands:
```
go clean
go mod tidy
go build
```

## running mallet
go run main.go local -dev-jump-host [ip address of dut]

## files to modify for config
`go/src/infra/cros/recovery/internal/localtlw/dutinfo/dutinfo.go`

