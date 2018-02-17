default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' < Makefile

build_rpcexplorer:
	cd ../../../go.chromium.org/luci/web && ./web.py build rpcexplorer

format:
	gofmt -s -w .

test:
	go test -cover ./...

# This assumes that gae.py is in PATH, i.e. go/env.py has been run.
# TODO(qyearsley): When there are front-end components, this may
# depend on more steps (e.g. fetching components, vulcanizing).
deploy_prod: build_rpcexplorer
	gae.py upload --switch --app-id=tricium-prod

deploy_dev: build_rpcexplorer
	gae.py upload --switch --app-id=tricium-dev

