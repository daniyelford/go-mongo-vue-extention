param(
    [Parameter(Mandatory = $true)]
    [string]$TestExe,

    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$TestArgs
)

$ErrorActionPreference = "Stop"

$dllSource = Join-Path $PSScriptRoot "..\NeuroCallAi"
$dllSource = (Resolve-Path $dllSource).Path

$testDirectory = Split-Path -Parent $TestExe

$dllNames = @(
    "onnxruntime.dll",
    "sherpa-onnx-c-api.dll",
    "sherpa-onnx-cxx-api.dll"
)

foreach ($dllName in $dllNames) {
    $source = Join-Path $dllSource $dllName

    if (-not (Test-Path $source)) {
        Write-Error "Required DLL not found: $source"
        exit 1
    }

    Copy-Item -LiteralPath $source -Destination $testDirectory -Force
}

& $TestExe @TestArgs

exit $LASTEXITCODE
