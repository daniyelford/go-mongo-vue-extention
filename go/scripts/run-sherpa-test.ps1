param(
    [Parameter(Mandatory = $true)]
    [string]$TestExe,

    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$TestArgs
)

$ErrorActionPreference = "Stop"

$dllBin = Join-Path $PSScriptRoot "..\build"
$dllBin = (Resolve-Path $dllBin).Path

$dllNames = @(
    "onnxruntime.dll",
    "sherpa-onnx-c-api.dll",
    "sherpa-onnx-cxx-api.dll"
)

foreach ($dllName in $dllNames) {
    $dllPath = Join-Path $dllBin $dllName

    if (-not (Test-Path -LiteralPath $dllPath -PathType Leaf)) {
        Write-Error "Required DLL not found: $dllPath"
        exit 1
    }
}

if (-not (Test-Path -LiteralPath $TestExe -PathType Leaf)) {
    Write-Error "Test executable not found: $TestExe"
    exit 1
}

$env:PATH = "$dllBin;$env:PATH"

& $TestExe @TestArgs
exit $LASTEXITCODE
