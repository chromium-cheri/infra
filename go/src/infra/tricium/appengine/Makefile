default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' < Makefile

build:
	cd ../../../go.chromium.org/luci/web && ./web.py build rpcexplorer
	cd frontend && make deps

format: go_env
	gofmt -s -w .

test: go_env
	go test -cover ./...

deploy_prod: build test
	gae.py upload --switch --app-id=tricium-prod

deploy_dev: build test
	gae.py upload --switch --app-id=tricium-dev

go_env:
	eval $(../../../../env.py)
