all: gen
	go build .
gen:
	protoc --go_out=../.. ./config/*.proto
