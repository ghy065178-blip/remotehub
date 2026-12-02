@echo off
setlocal
set "APP_DIR=%~dp0"
set "CFG_FILE=%USERPROFILE%\.remotehub\controller.json"

if exist "%CFG_FILE%" (
  findstr /C:"127.0.0.1:8780" "%CFG_FILE%" >nul
  if errorlevel 1 (
    start "" /B "%APP_DIR%remotehub.exe" launch -ui-listen 127.0.0.1:47900
    goto open_ui
  )
)

start "" /B "%APP_DIR%remotehub.exe" launch -with-hub -hub-listen 0.0.0.0:8780 -ui-listen 127.0.0.1:47900

:open_ui
timeout /t 2 /nobreak >nul
start "" "http://127.0.0.1:47900"
endlocal
