# Git File Isolator Analyzer

Consuming Tricium GIT_FILE_DETAILS data and producing a Tricium FILES data.

Deploy a new version of the analyzer using CIPD:

```
$ go build -o isolator
$ cipd create -pkg-def=cipd.yaml
<outputs the VERSION>
$ cipd set-tag PACKAGE -ref live VERSION
```
