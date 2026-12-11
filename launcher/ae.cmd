@echo off
rem assistantengineer launcher for Windows (best effort, not yet tested on Windows).
rem Compiles the helper on this computer from the source; nothing is downloaded.
setlocal
where go >nul 2>nul
if errorlevel 1 (
  echo {"status":"missing_go","message":"Go is not installed on this computer. Explain this in plain words and ask permission before installing anything."}
  exit /b 10
)
set "ROOT=%~dp0.."
if defined AE_PROJECT_DIR (set "PROJECT=%AE_PROJECT_DIR%") else (set "PROJECT=%CD%")
set "CACHE=%PROJECT%\.assistantengineer\bin"
if not exist "%CACHE%" mkdir "%CACHE%"
set "BIN=%CACHE%\assistantengineer.exe"
rem Go's build cache, temporary files and module folder stay inside the project
rem folder too, and are removed after a successful build.
set "SCRATCH=%CACHE%\scratch"
set "GOCACHE=%SCRATCH%\cache"
set "GOTMPDIR=%SCRATCH%\tmp"
set "GOPATH=%SCRATCH%\gopath"
if not exist "%GOCACHE%" mkdir "%GOCACHE%"
if not exist "%GOTMPDIR%" mkdir "%GOTMPDIR%"
if not exist "%GOPATH%" mkdir "%GOPATH%"
pushd "%ROOT%"
set GOFLAGS=-mod=readonly
set GOPROXY=off
set GOTOOLCHAIN=local
set CGO_ENABLED=0
go build -trimpath -buildvcs=false -o "%BIN%" ./cmd/assistantengineer
if errorlevel 1 (
  popd
  echo {"status":"build_failed","message":"The helper could not be built. Tell the user in plain words and offer to answer in the chat."}
  exit /b 11
)
popd
rmdir /s /q "%SCRATCH%" >nul 2>nul
set "AE_ROOT=%ROOT%"
"%BIN%" %*
exit /b %errorlevel%
