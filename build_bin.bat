@echo off
cd /d "%~dp0"

if not exist "bin" mkdir "bin"

echo [1/2] Stopping appxml.exe...
taskkill /F /IM appxml.exe >nul 2>&1

echo [2/2] Building bin\appxml.exe...
go build -ldflags "-H windowsgui" -o "bin\appxml.exe" "./cmd/appxml"
if errorlevel 1 goto err

echo.
echo [OK] bin\appxml.exe built successfully!
pause
exit /b 0

:err
echo.
echo [ERROR] Build failed!
pause
exit /b 1
