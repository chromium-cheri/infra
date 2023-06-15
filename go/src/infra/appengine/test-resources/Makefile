.PHONY: help build clean test devserver deploy_staging deploy_prod

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

build:
	cd frontend && npm run build

clean:
	cd frontend && rm -rf build/*
