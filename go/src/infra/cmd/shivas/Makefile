git_commit := $(shell git rev-parse HEAD)

.PHONY: shivas
shivas:
	go build -ldflags "-X main.Version=git:${git_commit}" -o shivas main.go

.PHONY: test
test:
	go test ./...
	go test ../../libs/skylab/autotest/hostinfo/...

.PHONY: clean
clean:
	$(RM) shivas
