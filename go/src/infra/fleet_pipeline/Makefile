all: exec

build: gen
	go build .

gen:
	rm -f ./generated/*.cfg
	protoc --go_out=../.. ./config/*.proto

cfg:
	./test.star 

exec: build cfg
	./fleet_pipeline \
		-config-dir generated/ \
		-scheduler-location us-central1 \
		-scheduler-service-account sa@project.com \
		-target-url http://test.com/do \
	  -grpc-addr - \
	  -http-addr localhost:8080 \
		-cron-serving-prefix /internal/fleet-pipeline/cron \
		-dev
