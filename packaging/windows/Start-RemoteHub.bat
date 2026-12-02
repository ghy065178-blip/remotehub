@echo off
setlocal
set "APP_DIR=%~dp0"
start "" /B "%APP_DIR%remotehub.exe" ui -listen 127.0.0.1:47900
timeout /t 1 /nobreak >nul
start "" "http://127.0.0.1:47900"
endlocal
