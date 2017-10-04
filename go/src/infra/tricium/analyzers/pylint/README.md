# PyLint

Tricium analyzer wrapper for PyLint (pylint.org).

Exposes the following PyLint Arguments:

* enable
* disable

Consumes Tricium FILES and producs Tricium RESULTS comments.

## Development and Testing

Local testing:

```
$ go build
$ ./pylint --input=test --output=output
```

## Deployment

Deploy a new version of the analyzer using CIPD:

```
$ go build
$ cipd create -pkg-def=cipd.yaml
<outputs the VERSION>
$ cipd set-ref infra/tricium/analyzer/pylint -ref live -version VERSION
```
