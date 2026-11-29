@echo off
setlocal

set "DLL_BIN=%~dp0..\NeuroCallAi\bin"
set "TEST_EXE=%~1"

if not exist "%TEST_EXE%" (
    echo Test executable not found: "%TEST_EXE%"
    exit /b 1
)

if not exist "%DLL_BIN%\onnxruntime.dll" (
    echo Required DLL not found: "%DLL_BIN%\onnxruntime.dll"
    exit /b 1
)

if not exist "%DLL_BIN%\sherpa-onnx-c-api.dll" (
    echo Required DLL not found: "%DLL_BIN%\sherpa-onnx-c-api.dll"
    exit /b 1
)

if not exist "%DLL_BIN%\sherpa-onnx-cxx-api.dll" (
    echo Required DLL not found: "%DLL_BIN%\sherpa-onnx-cxx-api.dll"
    exit /b 1
)

set "PATH=%DLL_BIN%;%PATH%"

shift

"%TEST_EXE%" %1 %2 %3 %4 %5 %6 %7 %8 %9
set "TEST_EXIT_CODE=%ERRORLEVEL%"

exit /b %TEST_EXIT_CODE%

