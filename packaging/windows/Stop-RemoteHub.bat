@echo off
taskkill /F /IM remotehub.exe >nul 2>&1
taskkill /F /IM remotehub-agent.exe >nul 2>&1
echo RemoteHub background processes stopped.
