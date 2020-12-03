package = infra/cmd/skylab_swarming_worker

.PHONY: all
all:
	go vet $(package)/...
	go test -cover -coverprofile=/tmp/tmp.out $(package)/...
	go build -o skylab_swarming_worker $(package)

.PHONY: push
push:
	scp skylab_swarming_worker skylab-staging:ayatane
