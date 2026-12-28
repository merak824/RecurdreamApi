#requires -Version 5.1
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$versionFile = Join-Path $root 'backend\cmd\server\VERSION'
$version = (Get-Content -LiteralPath $versionFile -Raw).Trim()
$target = 'merak-server'
$sshOptions = @('-o','BatchMode=yes','-o','ConnectTimeout=12','-o','StrictHostKeyChecking=yes')
$ssh = (Get-Command ssh.exe -ErrorAction Stop).Source
$scp = (Get-Command scp.exe -ErrorAction Stop).Source

function Write-DeploymentLog([string]$Message) {
    $log.AppendText("[$(Get-Date -Format 'HH:mm:ss')] $Message" + [Environment]::NewLine)
    $log.ScrollToCaret()
    [Windows.Forms.Application]::DoEvents()
}

function Invoke-DeploymentCommand([string]$File, [string[]]$Arguments, [switch]$Quiet) {
    # Windows PowerShell treats stderr from native programs as ErrorRecords.
    $ErrorActionPreference = 'Continue'
    $lines = @(& $File @Arguments 2>&1)
    $rc = $LASTEXITCODE
    $ErrorActionPreference = 'Stop'
    $output = ($lines | ForEach-Object { $_.ToString() }) -join [Environment]::NewLine
    if ($rc -ne 0) {
        Write-DeploymentLog (($lines | Select-Object -Last 18) -join [Environment]::NewLine)
        throw "$([IO.Path]::GetFileName($File)) 失败，退出码 $rc。请核对日志。"
    }
    if (!$Quiet -and $output) { Write-DeploymentLog $output }
    return $output
}

function Invoke-RemoteCommand([string]$Command, [switch]$Quiet) {
    Invoke-DeploymentCommand $ssh ($sshOptions + @($target, $Command)) -Quiet:$Quiet
}

function Invoke-SystemdScript([string[]]$Parameters) {
    foreach ($item in $Parameters) {
        if ($item -cnotmatch '^[A-Za-z0-9./-]+$') { throw '部署参数格式错误。' }
    }
    $content = [IO.File]::ReadAllText((Join-Path $root 'deploy\systemd-emergency.sh')).Replace([string][char]13, '')
    $data = [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($content))
    Invoke-RemoteCommand ("echo $data | base64 -d | sudo -n bash -s -- " + ($Parameters -join ' '))
}

function Get-ServiceCheck {
    $result = Invoke-SystemdScript @('check')
    $arch = [regex]::Match($result, '(?m)^ARCH=(amd64|arm64)\r?$').Groups[1].Value
    $hash = [regex]::Match($result, '(?m)^CURRENT=([a-f0-9]{64})\r?$').Groups[1].Value
    $boot = [regex]::Match($result, '(?m)^BOOT=([a-f0-9-]+)\r?$').Groups[1].Value
    if (!$arch -or !$hash -or !$boot) { throw '不能确认架构、当前程序或运行进程。' }
    [PSCustomObject]@{ Arch=$arch; Hash=$hash; Boot=$boot }
}

function New-DeploymentBinary([string]$Arch, [string]$Commit, [string]$Destination) {
    Write-DeploymentLog '正在本机检查并构建内嵌前端…'
    Invoke-DeploymentCommand 'pnpm.cmd' @('--dir',(Join-Path $root 'frontend'),'run','build') -Quiet | Out-Null
    if (!(Test-Path -LiteralPath (Join-Path $root 'backend\internal\web\dist\index.html') -PathType Leaf)) {
        throw '未生成前端入口。'
    }
    Write-DeploymentLog "正在本机编译 Linux $Arch，版本 $version…"
    $saved = @($env:GOOS, $env:GOARCH, $env:CGO_ENABLED)
    Push-Location -LiteralPath (Join-Path $root 'backend')
    try {
        $env:GOOS = 'linux'
        $env:GOARCH = $Arch
        $env:CGO_ENABLED = '0'
        $stamp = [DateTime]::UtcNow.ToString("yyyy-MM-dd'T'HH:mm:ss'Z'")
        $flags = "-s -w -X main.Version=$version -X main.Commit=$Commit -X main.Date=$stamp -X main.BuildType=release"
        Invoke-DeploymentCommand 'go.exe' @('build','-mod=readonly','-tags','embed','-trimpath','-buildvcs=false',
            '-ldflags',$flags,'-o',$Destination,'./cmd/server') | Out-Null
    } finally {
        $env:GOOS, $env:GOARCH, $env:CGO_ENABLED = $saved
        Pop-Location
    }
}

function Invoke-EmergencyDeployment {
    if ($version -cnotmatch '^(0|[1-9]\d{0,8})\.(0|[1-9]\d{0,8})\.(0|[1-9]\d{0,8})-rd\.[1-9]\d{0,8}$' -or
        (Get-Content -LiteralPath $versionFile -Raw).Trim() -cne $version) { throw '二开版本无效或已变化，请核对后重新打开。' }
    $commit = Invoke-DeploymentCommand 'git.exe' @('-C',$root,'rev-parse','--verify','HEAD') -Quiet
    if ($commit -cnotmatch '^[0-9a-f]{40}$') { throw '无法核对 Git 提交。' }
    $dirty = Invoke-DeploymentCommand 'git.exe' @('-C',$root,'status','--porcelain') -Quiet
    $note = if ($dirty) { "工作区有未提交改动。构建包含本地源码差异，提交号仅代表基线。" } else { '' }
    $state = Get-ServiceCheck
    $prompt = @(
        "目标 $target /opt/sub2api/sub2api  Linux $($state.Arch)"
        "应急安装 v$version  基线 $commit"
        $note
        '请先完成数据库备份并暂停后台更新。工具将上传程序、备份、替换并重载。失败时尝试恢复程序，数据库不会回退。确认继续吗？'
    ) -join [Environment]::NewLine
    if ([Windows.Forms.MessageBox]::Show($prompt,'确认 systemd 应急部署','YesNo','Warning','Button2') -ne 'Yes') { return }
    $binary = Join-Path ([IO.Path]::GetTempPath()) ('rd-build-' + [guid]::NewGuid().ToString('N'))
    $upload = ''
    try {
        New-DeploymentBinary $state.Arch $commit $binary
        if ((Invoke-DeploymentCommand 'git.exe' @('-C',$root,'rev-parse','HEAD') -Quiet) -cne $commit -or
            (Get-Content -LiteralPath $versionFile -Raw).Trim() -cne $version) { throw '构建期间提交或版本发生变化。' }
        $sha = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
        $upload = Invoke-RemoteCommand 'mktemp /tmp/rd-deploy-XXXXXXXXXXXX' -Quiet
        if ($upload -cnotmatch '^/tmp/rd-deploy-[a-zA-Z0-9]{12}$') { throw '远程暂存路径无效。' }
        Write-DeploymentLog '正在上传并复核程序、服务和运行版本…'
        Invoke-DeploymentCommand $scp ($sshOptions + @($binary, ($target + ':' + $upload))) | Out-Null
        Invoke-SystemdScript @('install',$upload,$version,$commit,$sha,$state.Arch,$state.Hash,$state.Boot) | Out-Null
        Write-DeploymentLog "已核实新进程与 v$version 构建一致。"
    } finally {
        if ($upload -cmatch '^/tmp/rd-deploy-[a-zA-Z0-9]{12}$') {
            try { Invoke-RemoteCommand "rm -f -- $upload" -Quiet | Out-Null }
            catch { Write-DeploymentLog "请人工检查暂存文件 $upload。" }
        }
        if (Test-Path -LiteralPath $binary -PathType Leaf) { Remove-Item -LiteralPath $binary -Force }
    }
}

Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()
$form = New-Object Windows.Forms.Form
$form.Text = 'Recurdream API · systemd 应急部署'
$form.Size = '760,540'
$form.MinimumSize = '740,440'
$form.StartPosition = 'CenterScreen'
$form.Font = New-Object Drawing.Font('Microsoft YaHei UI',9)
$head = New-Object Windows.Forms.Label
$head.Text = "本地版本 v$version       目标 $target  /opt/sub2api/sub2api"
$head.Location = '20,18'
$head.Size = '690,26'
$check = New-Object Windows.Forms.Button
$check.Text = '只读检查服务器'
$check.Location = '20,56'
$check.Size = '160,36'
$deploy = New-Object Windows.Forms.Button
$deploy.Text = '重新检查并应急部署'
$deploy.Location = '196,56'
$deploy.Size = '185,36'
$deploy.Enabled = $false
$log = New-Object Windows.Forms.TextBox
$log.Location = '20,112'
$log.Size = '700,362'
$log.Multiline = $true
$log.ReadOnly = $true
$log.ScrollBars = 'Vertical'
$log.Anchor = 'Top,Bottom,Left,Right'
$form.Controls.AddRange(@($head,$check,$deploy,$log))
$form.Add_FormClosing({ param($sender,$eventArgs) if (!$check.Enabled) { $eventArgs.Cancel = $true } })
$check.Add_Click({
    $check.Enabled = $false
    $deploy.Enabled = $false
    try {
        $state = Get-ServiceCheck
        Write-DeploymentLog "systemd 预检通过，当前架构 $($state.Arch)。"
        $deploy.Enabled = $true
    } catch { Write-DeploymentLog $_.Exception.Message }
    finally { $check.Enabled = $true }
})
$deploy.Add_Click({
    $check.Enabled = $false
    $deploy.Enabled = $false
    try { Invoke-EmergencyDeployment }
    catch { Write-DeploymentLog $_.Exception.Message }
    finally { $check.Enabled = $true }
})
Write-DeploymentLog '日常升级请使用后台版本菜单。只有点击检查后才会连接服务器。'
[void]$form.ShowDialog()
