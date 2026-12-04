@echo off
setlocal
cd /d "%~dp0"
if not exist "Benkyoukai_Golang\config\config.local.yaml" (
    echo Missing Benkyoukai_Golang\config\config.local.yaml with local JWT secrets.
    exit /b 1
)
docker compose -f compose.yaml up -d --build --wait
if errorlevel 1 exit /b 1
if not defined BENKYOUKAI_WEB_PORT set "BENKYOUKAI_WEB_PORT=5173"
echo Open http://localhost:%BENKYOUKAI_WEB_PORT%/
