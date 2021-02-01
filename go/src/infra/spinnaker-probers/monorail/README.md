To run the prober:

```
CGO_ENABLED=0 go build -ldflags “-extldflags=-static” ./ext_probe.go
cloudprober --config_file=monorail.cfg
```
