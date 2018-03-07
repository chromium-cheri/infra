.PHONY: test

default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

generate:
	cd api/testresults && go generate

build: generate format
	go build ...

format:
	cd api && gofmt -s -w .
	cd frontend && gofmt -s -w .

getversion:
	$(eval VERS := $(shell ../../../../../luci/appengine/components/tools/calculate_version.py | cut -c 1-35))
	echo version is $(VERS)

deploy_prod: build getversion
	gcloud app deploy --promote --stop-previous-version api/app.yaml dispatch.yaml --project shamwow-191817 --version $(VERS)

serve:
	cd api && go run main.go
