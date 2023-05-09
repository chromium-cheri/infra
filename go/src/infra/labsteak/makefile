bin=./labsteak
ingestpath=./generated/v1LS.json



v1gen: build
	$(bin) v1

ingest: build
	$(bin) v1 --input $(ingestpath)

build: clean
	go build

clean:
	rm -f $(bin)
	rm -f ./generated/*.json