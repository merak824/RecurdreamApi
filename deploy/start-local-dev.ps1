param([string]$DevDirectory = (Join-Path (Split-Path -Parent (Split-Path -Parent $PSScriptRoot)) 'dev'))
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path -Parent $PSScriptRoot
$launcher = Join-Path $DevDirectory 'start-dev.ps1'
if (-not (Test-Path -LiteralPath $launcher)) {
    throw "找不到本机开发环境启动器：$launcher"
}
& $launcher -ProjectRoot $projectRoot
