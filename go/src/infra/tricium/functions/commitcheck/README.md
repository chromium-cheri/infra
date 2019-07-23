# Commitmsg Analyzer

Consuming Tricium FILES data and producing a Tricium RESULTS data with comments,
one per file in the FILES data.


It will check for the presence of both TEST= and BUG= entries, adding gerrit
comments if absent. It will further verify the BUG= value suggesting that it
conform to one of the following formats:

crbug.com/123
http://crbug.com/123
https://crbug.com/123
crosbug.com/p/123
http://crosbug.com/p/123
https://crosbug.com/p/123
b/123
http://b/123

From discussion at https://bugs.chromium.org/p/chromium/issues/detail?id=979733

## Development and Testing

Local testing:

```
$ go build
$ ./commitcheck --input=test --output=out
```

## Deployment

Deploy a new version of the analyzer using CIPD:

```
$ go build
$ cipd create -pkg-def=cipd.yaml
<outputs the VERSION>
$ cipd set-ref infra/tricium/function/commitcheck -ref live -version VERSION
```
