@echo off
setlocal
set "APP_DIR=%~dp0"
powershell -NoProfile -WindowStyle Hidden -Command "Start-Process -FilePath '%APP_DIR%remotehub.exe' -WorkingDirectory '%APP_DIR%' -WindowStyle Hidden"
endlocal
