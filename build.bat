@echo off
echo ==================================================
echo Building devCleaner Cross-Platform Binaries
echo ==================================================

echo [1/4] Building Windows x64 (devcleaner.exe)...
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-s -w" -o devcleaner.exe main.go

echo [2/4] Building Linux x64 (devcleaner-linux)...
set GOOS=linux
set GOARCH=amd64
go build -ldflags="-s -w" -o devcleaner-linux main.go

echo [3/4] Building macOS Apple Silicon (devcleaner-darwin-arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -ldflags="-s -w" -o devcleaner-darwin-arm64 main.go

echo [4/4] Building macOS Intel (devcleaner-darwin-amd64)...
set GOOS=darwin
set GOARCH=amd64
go build -ldflags="-s -w" -o devcleaner-darwin-amd64 main.go

echo.
echo Build completed successfully! Generated binaries:
dir /b devcleaner*
echo ==================================================
