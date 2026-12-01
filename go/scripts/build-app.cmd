@echo off
setlocal

set "ROOT=%~dp0.."
set "BUILD_DIR=%ROOT%\build"
set "APP_EXE=%BUILD_DIR%\server-local.exe"

if not exist "%BUILD_DIR%" mkdir "%BUILD_DIR%"

for %%D in (
    onnxruntime.dll
    sherpa-onnx-c-api.dll
    sherpa-onnx-cxx-api.dll
) do (
    if not exist "%BUILD_DIR%\%%D" (
        echo Required DLL not found: "%BUILD_DIR%\%%D"
        echo Restore the DLLs to build before building.
        exit /b 1
    )
)

pushd "%ROOT%"

echo Building integrated application...
go build -o "%APP_EXE%" .

set "BUILD_EXIT_CODE=%ERRORLEVEL%"

popd

if not "%BUILD_EXIT_CODE%"=="0" (
    echo Build failed.
    exit /b %BUILD_EXIT_CODE%
)

echo Build successful: "%APP_EXE%"
echo Sherpa DLLs remain in build directory.
exit /b 0
