@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul || (echo Go is not installed. Get it from https://go.dev/dl/ & pause & exit /b 1)
for /f tokens^=2^ delims^=^" %%v in ('findstr /c:"Version = " internal\server\server.go') do set VER=%%v
set OUT=AUTOFOREZ-%VER%.exe
go mod tidy
go build -trimpath -ldflags "-H windowsgui -s -w" -o %OUT% ./cmd/autoforez
if errorlevel 1 (echo Build failed & pause & exit /b 1)
echo Done: %OUT%
pause
