@echo off
echo Building WebAssembly...

REM 复制 Go 的 wasm_exec.js 文件
where go >nul 2>nul
if %ERRORLEVEL% neq 0 (
	echo Error: Go not found in PATH
	exit /b 1
)

for /f "delims=" %%i in ('go env GOROOT') do set GOROOT=%%i

if not exist "%GOROOT%\misc\wasm\wasm_exec.js" (
	echo Error: wasm_exec.js not found
	exit /b 1
)

copy "%GOROOT%\misc\wasm\wasm_exec.js" wasm\wasm_exec.js >nul
if %ERRORLEVEL% neq 0 (
	echo Error: Failed to copy wasm_exec.js
	exit /b 1
)

echo Copied wasm_exec.js

REM 编译为 WebAssembly
echo Compiling to WebAssembly...
set GOOS=js
set GOARCH=wasm
go build -tags netgo -ldflags="-s -w" -o main.wasm main.go

if %ERRORLEVEL% neq 0 (
	echo Error: Build failed
	exit /b 1
)

echo Build successful!
echo Output: main.wasm
echo.
echo You can now run a local server to test the game:
echo   python -m http.server 8080
echo Or use any other HTTP server
