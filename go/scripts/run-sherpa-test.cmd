@echo off
setlocal

set "DLL_SOURCE=%~dp0..\NeuroCallAi"
set "TEST_EXE=%~1"

if not exist "%TEST_EXE%" (
    echo Test executable not found: "%TEST_EXE%"
    exit /b 1
)

set "TEST_DIR=%~dp1"

copy /Y "%DLL_SOURCE%\onnxruntime.dll" "%TEST_DIR%" >nul
if errorlevel 1 exit /b 1

copy /Y "%DLL_SOURCE%\sherpa-onnx-c-api.dll" "%TEST_DIR%" >nul
if errorlevel 1 exit /b 1

copy /Y "%DLL_SOURCE%\sherpa-onnx-cxx-api.dll" "%TEST_DIR%" >nul
if errorlevel 1 exit /b 1

shift
"%TEST_EXE%" %2 %3 %4 %5 %6 %7 %8 %9

exit /b %ERRORLEVEL%
