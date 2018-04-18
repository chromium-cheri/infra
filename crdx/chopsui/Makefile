help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

deps:
	npm install
	bower install

wct: deps
	xvfb-run go run ../../go/src/infra/tools/wct/wct.go -base=. -chrome=google-chrome

wct_debug: deps
	go run ../../go/src/infra/tools/wct/wct.go -base=. -chrome=google-chrome -persist -timeout 10000000
