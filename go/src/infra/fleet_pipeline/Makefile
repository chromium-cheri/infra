all: exec

build: gen
	go build .

gen:
	protoc --go_out=../.. ./config/*.proto

exec: build
	./fleet_pipeline
