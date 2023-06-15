.PHONY: help build clean test devserver deploy_staging deploy_prod
DEV_CLOUD_PROJECT = eswar-celab-prototype

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

build:
	cd frontend && npm run build

clean:
	cd frontend && rm -f src/build/*

test:
	go test -race -count 10 -failfast ./...
	cd frontend && npm test -- --watchAll=false

frontend-dev:
	cd frontend && npm start
