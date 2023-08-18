.PHONY: help build clean
DEV_CLOUD_PROJECT = findit-for-me-staging

help:
	@echo "Available commands:"
	@sed -n '/^[a-zA-Z0-9_]*:/s/:.*//p' <Makefile

build: clean
	cd frontend && npm ci && npm run build && cp -R build ../static

emulator:
	set DATASTORE_DATASET=$(DEV_CLOUD_PROJECT)
	set DATASTORE_EMULATOR_HOST=localhost:8081
	set DATASTORE_EMULATOR_HOST_PATH=localhost:8081/datastore
	set DATASTORE_HOST=http://localhost:8081
	set DATASTORE_PROJECT_ID=$(DEV_CLOUD_PROJECT)
	gcloud beta emulators datastore start --consistency=1.0

clean:
	rm -rf static && rm -rf frontend/build

backend-dev:
	go run main.go -cloud-project chrome-test-health-staging

frontend-dev:
	cd frontend && npm start

runlocal:
	$(MAKE) -j3 emulator backend-dev
