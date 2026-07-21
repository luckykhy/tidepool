.PHONY: build build-server run clean

build:
	go build -o bin/tidepool.exe ./cmd/tidepool

build-server:
	go build -o bin/tidepool-server.exe ./cmd/tidepool-server

run:
	go run ./cmd/tidepool

clean:
	rm -rf bin/
