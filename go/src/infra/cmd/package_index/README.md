package_index generates kzips for [Kythe](https://g3doc.corp.google.com/devtools/grok/kythe/g3doc/index.md?cl=head) to use in generating cross-references in Code Search.

For more information on package_index and its usage, refer to the [documentation](https://g3doc.corp.google.com/company/teams/chrome/ops/core_infra/source/codesearch/running_package_index_locally.md?cl=head) on the ChOps Eng portal.

# Developing

To build package_index, run
```shell
$ go build
```

You can test package_index by running
```shell
$ go test -run TestPackageIndexUnix # or TestPackageIndexWindows
```

# Uploading to CIPD

The linux and windows binaries are located on to CIPD under [infra/tools/package_index](https://chrome-infra-packages.appspot.com/p/infra/tools/package_index/). To upload an updated version to CIPD, first navigate to [infra/infra/build/packages](https://source.chromium.org/chromium/infra/infra/+/master:build/packages/).

If building for linux, run
```shell
GOOS=linux GOARCH=amd64  vpython ../build.py --upload package_index.yaml 
```

Or, if building for windows, run
```shell
GOOS=windows GOARCH=amd64  vpython ../build.py --upload package_index.yaml 
```

You may need to check CIPD to make sure the instances uploaded are set to the latest ref.
