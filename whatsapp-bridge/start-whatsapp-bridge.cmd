@echo off
setlocal
cd /d "%~dp0"
echo Starting WhatsApp Bridge from %CD%
go run .
if errorlevel 1 (
    echo.
    echo The WhatsApp Bridge stopped with an error.
    pause
)
