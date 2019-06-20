GCP_PROJECT ?= $(shell bash -c 'read -p "GCP Project: " GCP_PROJECT; echo $$GCP_PROJECT')
GCS_BUCKET ?= $(shell bash -c 'read -p "GCS Bucket: " GCS_BUCKET; echo $$GCS_BUCKET')
PUBSUB_TOPIC ?= $(shell bash -c 'read -p "Pub/Sub Topic: " PUBSUB_TOPIC; echo $$PUBSUB_TOPIC')
SQL_INSTANCE ?= $(shell bash -c 'read -p "SQL Instance: " SQL_INSTANCE; echo $$SQL_INSTANCE')

MASTER_DATA ?= "TRUE"

help:
	@echo 'Available Commands:'
	@sed -n '/^[a-zA-Z0-9_.]*:/s/:.*//p' < Makefile

clean:
	rm -rf vendor

deploy: deploy_export deploy_import

deploy_export: vendor
	gcloud --project="$(GCP_PROJECT)" \
		functions deploy Export \
		--runtime="go111" \
		--set-env-vars="GCS_BUCKET=$(GCS_BUCKET),MASTER_DATA=$(MASTER_DATA),SQL_INSTANCE=$(SQL_INSTANCE)" \
		--trigger-topic="$(PUBSUB_TOPIC)"

deploy_import: vendor
	gcloud --project="$(GCP_PROJECT)" \
		functions deploy Import \
		--runtime="go111" \
		--set-env-vars="SQL_INSTANCE=$(SQL_INSTANCE)" \
		--trigger-event="google.storage.object.finalize" \
		--trigger-resource="$(GCS_BUCKET)"

test:
	go test -v ./...

vendor:
	go mod vendor
