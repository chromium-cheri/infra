.PHONY: satlab
satlab:
	go build -o satlab -- .
# For local development only, TODO(gregorynisbet): remove this line.
	cp ./satlab ~/satlab

.PHONY: test
test:
	go test ./...

.PHONY: check
check: test

.PHONY: clean
clean:
	$(RM) ./satlab

.PHONY: vet
vet:
	go vet ./...

.PHONY: fmt
fmt:
	go fmt ./...
