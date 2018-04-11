# Clang-Format Analyzer

Tricium analyzer checking that the author has run clang-format on each C/C++
file in the patch.

Issues detected:

* Unformatted: Author did not run clang-format

Consumes Tricium FILES and producs Tricium RESULTS comments.

## Development and Testing

Local testing:

```
$ go build
$ ./clang-format --input=test --output=output
```

## Deployment

Deploy a new version of the analyzer using CIPD:

```
$ go build
$ cipd create -pkg-def=cipd.yaml
<outputs the VERSION>
$ cipd set-ref infra/tricium/function/clang-format -ref live -version VERSION
```
