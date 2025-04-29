.PHONY: test
default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

node_deps:
	npm ci

typecheck: node_deps
	npm run typecheck

build_react: node_deps typecheck
	npm run build

build: build_react

clean:
	rm scripts/bundle.js*
