.PHONY: skylab
skylab: check-environment
	go build -o skylab -- main.go

.PHONY: gen
gen: check-environment
	go generate ./...

.PHONY: test
test: check-environment
	go test ./...

.PHONY: check
check: test

.PHONY: clean
clean: check-environment
	$(RM) ./skylab

.PHONY: check-environment
check-environment:
	@(env | grep -q '^GOPATH.*infra/go/[.]vendor') || \
		{ 1>&2 echo 'not in infra gopath workspace'; exit 1; }
