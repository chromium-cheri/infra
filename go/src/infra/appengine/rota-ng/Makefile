default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

build:

clean:

deps:

format:
	gofmt -s -w .

#test: build
#	go test --cover

deploy_prod:

deploy_prod_run:

devserver:
	./gae.py devserver -p ./app -A rota-ng
