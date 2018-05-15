# Go Formatter Analyzer

Tricium analyzer checking that gofmt has been run on go files.

Issues detected:

* Unformatted: gofmt has not been run

Consumes Tricium FILES and producs Tricium RESULTS comments.

## Development and Testing

Local testing:

```
$ go build
$ ./goformatter --input=test --output=output
```

## Deployment

Deploy a new version of the analyzer using CIPD:

```
$ go build
$ cipd create -pkg-def=cipd.yaml
<outputs the VERSION>
$ cipd set-ref infra/tricium/function/goformatter -ref live -version VERSION
```
