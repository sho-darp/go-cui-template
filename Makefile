APP_NAME := go-cui-template

build:
	go build -o bin/$(APP_NAME)

run:
	go run ./... 

test:
	go test ./...

lint:
	golangci-lint run

clean:
	rm -rf bin
