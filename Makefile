.PHONY: all build clean windows linux darwin-arm64 darwin-amd64

all: windows linux darwin-arm64 darwin-amd64

build:
	go build -ldflags="-s -w" -o devcleaner main.go

windows:
	GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o devcleaner.exe main.go

linux:
	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o devcleaner-linux main.go

darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o devcleaner-darwin-arm64 main.go

darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o devcleaner-darwin-amd64 main.go

clean:
	rm -f devcleaner devcleaner.exe devcleaner-linux devcleaner-darwin-*
