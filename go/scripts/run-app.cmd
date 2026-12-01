@echo off
setlocal

set "ROOT=%~dp0.."
set "BUILD_DIR=%ROOT%\build"
set "APP_EXE=%BUILD_DIR%\server-local.exe"

if not exist "%APP_EXE%" (
    echo Application executable not found.
    echo Run scripts\build-app.cmd first.
    exit /b 1
)

for %%D in (
    onnxruntime.dll
    sherpa-onnx-c-api.dll
    sherpa-onnx-cxx-api.dll
) do (
    if not exist "%BUILD_DIR%\%%D" (
        echo Required DLL not found: %%D
        echo Run scripts\build-app.cmd first.
        exit /b 1
    )
)

echo Starting application from project root...
pushd "%ROOT%"

"%APP_EXE%" %*
set "APP_EXIT_CODE=%ERRORLEVEL%"

popd

exit /b %APP_EXIT_CODE%
