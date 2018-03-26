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

deploy_prod: getversion
	gcloud app deploy --promote --stop-previous-version frontend/app.yaml api/app.yaml dispatch.yaml --project test-trove --version $(VERS)

drop_spanner_db:
	gcloud spanner databases delete testresults --instance=test-instance --project=test-trove

create_spanner_db:
	gcloud spanner databases create testresults --instance=test-instance --project=test-trove
	gcloud spanner databases ddl update testresults --instance=test-instance --ddl="$$(< api/schema.ddl)" --project=test-trove

