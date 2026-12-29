#!/bin/sh
# Build RetailPulse.exe + RetailPulse-Setup.exe (Windows amd64, pure Go).
set -e
cd "$(dirname "$0")"
export CGO_ENABLED=0 GOOS=windows GOARCH=amd64
go build -ldflags="-H windowsgui -s -w" -o RetailPulse.exe .
mkdir -p installer/assets
cp RetailPulse.exe installer/assets/RetailPulse.exe
cp RetailPulse.ico installer/assets/RetailPulse.ico
cd installer
go build -ldflags="-H windowsgui -s -w" -o ../RetailPulse-Setup.exe .
cd ..
echo "Built RetailPulse.exe and RetailPulse-Setup.exe (version 2.1.0)"
