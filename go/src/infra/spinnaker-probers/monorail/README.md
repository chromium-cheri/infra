This prober is not ready. 
Nothing, including source code location, is permanent.

Do NOT use 
```
eval `../../go/env.py`
```
in this directory. This will set GO environment variables/paths to ChOps
specific ones and cloudprober is not available in ChOps' go environment.

### Set up
Instructions to download `cloudprober` are found at https://cloudprober.org/getting-started/

You may also need to run the following before using the `cloudprober` package:
```
export GOPATH=$(go env GOPATH)
export PATH=$PATH:$(go env GOPATH)/bin
```

### Run the prober
Before running cloudprober for the first time, or after every
change to ext_probe.go, compile ./exp_probe:
```
CGO_ENABLED=0 go build -ldflags “-extldflags=-static” ./ext_probe.go
```

Run the prober
```
cloudprober --config_file=monorail.cfg
```
