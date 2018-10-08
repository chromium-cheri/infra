default: help

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

devserver:
	dev_appserver.py cmd/app/app_local.yaml

devserver-remote:
	dev_appserver.py --host 0.0.0.0 --enable_host_checking no cmd/app/app_local.yaml

push-staging:
	gcloud app deploy cmd/app/app_staging.yaml --project google.com:rota-ng-staging

push-prod:
	gcloud app deploy cmd/app/app_prod.yaml --project google.com:rota-ng
