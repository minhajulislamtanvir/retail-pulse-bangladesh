@echo off
rem Build RetailPulse.exe + RetailPulse-Setup.exe on Windows (Go 1.23+).
set CGO_ENABLED=0
set GOOS=windows
set GOARCH=amd64
go build -ldflags="-H windowsgui -s -w" -o RetailPulse.exe . || exit /b 1
if not exist installer\assets mkdir installer\assets
copy /Y RetailPulse.exe installer\assets\RetailPulse.exe >nul
copy /Y RetailPulse.ico installer\assets\RetailPulse.ico >nul
cd installer
go build -ldflags="-H windowsgui -s -w" -o ..\RetailPulse-Setup.exe . || exit /b 1
cd ..
echo Built RetailPulse.exe and RetailPulse-Setup.exe (version 2.1.0)
