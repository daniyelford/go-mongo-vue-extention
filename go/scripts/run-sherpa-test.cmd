@echo off
setlocal

set "ROOT=%~dp0.."
set "DLL_BIN=%ROOT%\build"
set "TEST_EXE=%~1"

if not exist "%TEST_EXE%" (
    echo Test executable not found: "%TEST_EXE%"
    exit /b 1
)

for %%D in (
    onnxruntime.dll
    sherpa-onnx-c-api.dll
    sherpa-onnx-cxx-api.dll
) do (
    if not exist "%DLL_BIN%\%%D" (
        echo Required DLL not found: "%DLL_BIN%\%%D"
        exit /b 1
    )
)

set "PATH=%DLL_BIN%;%PATH%"

"%TEST_EXE%" %2 %3 %4 %5 %6 %7 %8 %9
exit /b %ERRORLEVEL%
