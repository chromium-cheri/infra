.PHONY: shivas
shivas:
	@$(RM) shivas
	go test ./...
	go build -o shivas main.go

# Build a version of shivas targeted specifically
# at a version of UFS running locally.
.PHONY: dev
dev:
	go test ./...

.PHONY: test
test:
	go test ./...

.PHONY: clean
clean:
	$(RM) shivas
