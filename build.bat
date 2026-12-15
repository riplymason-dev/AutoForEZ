@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul || (echo Go is not installed. Get it from https://go.dev/dl/ & pause & exit /b 1)
go mod tidy
go build -trimpath -ldflags "-H windowsgui -s -w" -o AUTOFOREZ.exe ./cmd/autoforez
if errorlevel 1 (echo Build failed & pause & exit /b 1)
echo Done: AUTOFOREZ.exe
pause
