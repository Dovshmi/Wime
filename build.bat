@echo off
cd /d "%~dp0"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -ldflags="-H windowsgui -s -w" -o Wime.exe .
if errorlevel 1 exit /b 1
echo Built Wime.exe
