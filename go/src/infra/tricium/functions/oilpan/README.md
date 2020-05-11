# Oilpan Analyzer

Tricium analyzer for oilpan.

## Development and Testing

Local testing:

```
$ go build
$ ./oilpan --input=test --output=out
```

## Deployment

Deploy a new version of the analyzer using CIPD:

```
$ go build
$ cipd create -pkg-def=cipd.yaml
<outputs the VERSION>
$ cipd set-ref infra/tricium/function/oilpan -ref live -version VERSION
```
