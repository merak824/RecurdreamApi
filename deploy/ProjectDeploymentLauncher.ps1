#requires -Version 5.1
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
[Windows.Forms.Application]::EnableVisualStyles()
$root = Split-Path -Parent $PSScriptRoot
$version = (Get-Content -LiteralPath (Join-Path $root 'backend\cmd\server\VERSION') -Raw).Trim()
$ssh = Join-Path $env:WINDIR 'System32\OpenSSH\ssh.exe'; $scp = Join-Path $env:WINDIR 'System32\OpenSSH\scp.exe'
if (!(Test-Path $ssh)) { $ssh = (Get-Command ssh.exe -ErrorAction Stop).Source; $scp = (Get-Command scp.exe -ErrorAction Stop).Source }
$script:mode = 'unknown'; $script:statusText = ''
function Log([string]$m) { $log.AppendText("[$(Get-Date -Format 'HH:mm:ss')] $m`r`n"); $log.SelectionStart=$log.TextLength; $log.ScrollToCaret(); [Windows.Forms.Application]::DoEvents() }
function Q([string]$s) { '"'+$s.Replace('"','\"')+'"' }
function Run([string]$exe,[string[]]$argList) {
  $i=New-Object Diagnostics.ProcessStartInfo; $i.FileName=$exe; $i.Arguments=(($argList|%{Q ([string]$_)}) -join ' '); $i.WorkingDirectory=$root; $i.UseShellExecute=$false; $i.CreateNoWindow=$true; $i.RedirectStandardOutput=$true; $i.RedirectStandardError=$true
  $p=New-Object Diagnostics.Process; $p.StartInfo=$i; [void]$p.Start(); $o=$p.StandardOutput.ReadToEnd(); $e=$p.StandardError.ReadToEnd(); $p.WaitForExit(); if($o.Trim()){Log $o.TrimEnd()}; if($e.Trim()){Log $e.TrimEnd()}; if($p.ExitCode -ne 0){throw "$([IO.Path]::GetFileName($exe)) exited $($p.ExitCode)"}; return $o
}
function SSH([string]$cmd) { Run $ssh @('-o','BatchMode=yes','-o','ConnectTimeout=12','merak-server',$cmd) }
function RemoteStatus {
  $lines=@('set -eu','base=/data/sub2api','marker=unknown','if sudo -n test -r "$base/state/deployment-mode"; then marker=$(sudo -n cat "$base/state/deployment-mode"); fi','docker_apps=$(sudo -n docker ps --format ''{{.Names}}'' 2>/dev/null | grep -E ''^sub2api-(blue|green)$'' | paste -sd, - || true)','systemd=$(sudo -n systemctl is-active sub2api 2>/dev/null || true)','printf ''MARKER=%s\nDOCKER_APPS=%s\nSYSTEMD=%s\n'' "$marker" "$docker_apps" "${systemd:-inactive}"'); SSH ($lines -join '; ')
}
function InferMode([string]$s) {
  $mark=[regex]::Match($s,'(?m)^MARKER=(.*)$').Groups[1].Value.Trim(); $apps=[regex]::Match($s,'(?m)^DOCKER_APPS=(.*)$').Groups[1].Value.Trim(); $sys=[regex]::Match($s,'(?m)^SYSTEMD=(.*)$').Groups[1].Value.Trim()
  $observed='none'; if($apps -and $sys -eq 'active'){return 'ambiguous'}; if($apps){$observed='docker-blue-green'}elseif($sys -eq 'active'){$observed='systemd'}; if($mark -in @('docker-blue-green','systemd') -and $observed -ne 'none' -and $mark -ne $observed){return 'ambiguous'}; return $observed
}
function CheckDirty {
  $git=(Get-Command git.exe -ErrorAction Stop).Source; $s=Run $git @('status','--porcelain'); if($s.Trim()){return [Windows.Forms.MessageBox]::Show("工作区有未提交改动。启动器不会暂存、覆盖或还原它们。仍继续吗？",'确认工作区改动','YesNo','Warning') -eq 'Yes'}; return $true
}
function DeployDocker {
  $tag="sub2api-hot:$version-launcher"; $archive=Join-Path $env:TEMP ("sub2api-"+[guid]::NewGuid().ToString('N')+'.tar'); $remoteFile='/tmp/sub2api-launcher-'+[guid]::NewGuid().ToString('N')+'.tar'
  try { Log "本地构建镜像 $tag"; Run 'docker.exe' @('build','-t',$tag,'-f',(Join-Path $root 'Dockerfile'),$root)|Out-Null; Run 'docker.exe' @('save','-o',$archive,$tag)|Out-Null; Run $scp @('-o','BatchMode=yes',$archive,"merak-server:$remoteFile")|Out-Null; Log '调用服务器现有 hot-deploy.sh（Docker 双槽流程）'; SSH "set -eu; sudo -n bash -c 'trap \"rm -f $remoteFile\" EXIT; env KEEP_OLD=true DRAIN_SECONDS=60 bash /data/sub2api/hot-deploy.sh --load-image $remoteFile --keep-old'; sudo -n install -d -m 0755 /data/sub2api/state; printf '%s\n' docker-blue-green | sudo -n tee /data/sub2api/state/deployment-mode >/dev/null; sudo -n rm -f $remoteFile"|Out-Null; Log 'Docker 双槽更新成功。' } finally {Remove-Item -LiteralPath $archive -Force -ErrorAction SilentlyContinue}
}
function DeploySystemd {
  $pnpm=(Get-Command pnpm.cmd -ErrorAction SilentlyContinue).Source; if(!$pnpm){throw '找不到 pnpm.cmd。'}; $go=(Get-Command go.exe -ErrorAction Stop).Source; $out=Join-Path $env:TEMP ('sub2api-linux-'+[guid]::NewGuid().ToString('N')); $remoteFile='/tmp/sub2api-launcher-'+[guid]::NewGuid().ToString('N')
  try { Log '构建嵌入式前端'; Run $pnpm @('--dir',(Join-Path $root 'frontend'),'run','build')|Out-Null; Log '交叉编译 Linux amd64'; $env:GOOS='linux';$env:GOARCH='amd64';$env:CGO_ENABLED='0'; Run $go @('build','-tags','embed','-trimpath','-ldflags',"-s -w -X main.Version=$version -X main.BuildType=release",'-o',$out,'./cmd/server')|Out-Null; Run $scp @('-o','BatchMode=yes',$out,"merak-server:$remoteFile")|Out-Null
    $remote=@"
set -eu
pid=`$(sudo -n systemctl show -p MainPID --value sub2api)
[ "`$pid" -gt 1 ] || { echo no-active-systemd-mainpid >&2; exit 1; }
exe=`$(sudo -n readlink -f /proc/`$pid/exe)
[ -x "`$exe" ] || exit 1
trap 'sudo -n rm -f $remoteFile' EXIT
if ! sudo -n "`$exe" -graceful-check 2>/dev/null | grep -qx sub2api-graceful-v1; then echo current-systemd-binary-lacks-graceful-supervisor >&2; exit 1; fi
backup="`$exe.launcher-backup-`$(date +%Y%m%d%H%M%S%N)"
sudo -n cp -p "`$exe" "`$backup"
sudo -n install -m `$(sudo -n stat -c %a "`$exe") "`$remoteFile" "`$exe.new"
sudo -n chown --reference="`$exe" "`$exe.new"
sudo -n mv -f "`$exe.new" "`$exe"
if ! sudo -n systemctl reload sub2api; then sudo -n cp -p "`$backup" "`$exe"; sudo -n systemctl reload sub2api || true; exit 1; fi
ok=0
for n in 1 2 3 4 5 6 7 8 9 10; do if sudo -n systemctl is-active --quiet sub2api && curl -fsS --max-time 2 http://127.0.0.1:8080/health >/dev/null; then ok=1; break; fi; sleep 2; done
if [ "$ok" -ne 1 ]; then sudo -n cp -p "`$backup" "`$exe"; sudo -n systemctl reload sub2api || true; exit 1; fi
sudo -n install -d -m 0755 /data/sub2api/state
printf '%s\n' systemd | sudo -n tee /data/sub2api/state/deployment-mode >/dev/null
sudo -n rm -f "$remoteFile"
echo systemd-reload-and-health-check-succeeded
"@; SSH $remote|Out-Null; Log 'systemd 平滑重载和健康检查成功。'
  } finally {Remove-Item -LiteralPath $out -Force -ErrorAction SilentlyContinue; Remove-Item Env:GOOS,Env:GOARCH,Env:CGO_ENABLED -ErrorAction SilentlyContinue}
}
$form=New-Object Windows.Forms.Form; $form.Text='Recurdream 项目部署';$form.Size='760,560';$form.MinimumSize='700,500';$form.StartPosition='CenterScreen';$form.Font=New-Object Drawing.Font('Microsoft YaHei UI',9)
$head=New-Object Windows.Forms.Label;$head.Text="本地版本：$version    目标：merak-server:/data/sub2api";$head.Location='18,16';$head.Size='710,28';$form.Controls.Add($head)
$docker=New-Object Windows.Forms.RadioButton;$docker.Text='Docker 蓝绿（Nginx 切流 / 旧槽排空）';$docker.Location='22,58';$docker.Size='360,26';$docker.Checked=$true;$form.Controls.Add($docker)
$systemd=New-Object Windows.Forms.RadioButton;$systemd.Text='systemd 进程热升级（Supervisor / SIGUSR2）';$systemd.Location='22,88';$systemd.Size='420,26';$form.Controls.Add($systemd)
$status=New-Object Windows.Forms.Label;$status.Text='服务器状态：尚未只读检查';$status.Location='22,125';$status.Size='700,25';$form.Controls.Add($status)
$check=New-Object Windows.Forms.Button;$check.Text='只读检查服务器';$check.Location='22,158';$check.Size='150,34';$form.Controls.Add($check)
$deploy=New-Object Windows.Forms.Button;$deploy.Text='预检并部署所选方式';$deploy.Location='185,158';$deploy.Size='190,34';$form.Controls.Add($deploy)
$log=New-Object Windows.Forms.TextBox;$log.Location='22,208';$log.Size='700,280';$log.Multiline=$true;$log.ReadOnly=$true;$log.ScrollBars='Vertical';$log.Anchor='Top,Bottom,Left,Right';$form.Controls.Add($log)
$note=New-Object Windows.Forms.Label;$note.Text='跨模式迁移暂不支持；模式不一致时拒绝操作，不会自动停服或删除资源。';$note.Location='22,500';$note.Size='700,30';$note.Anchor='Bottom,Left,Right';$form.Controls.Add($note)
$check.Add_Click({try{$check.Enabled=$false;Log 'SSH 只读检查中...';$script:statusText=RemoteStatus;$script:mode=InferMode $script:statusText;Log $script:statusText.TrimEnd();$status.Text="服务器识别模式：$script:mode"}catch{Log $_.Exception.Message;$status.Text='服务器状态：检查失败';[Windows.Forms.MessageBox]::Show($_.Exception.Message,'SSH 预检失败','OK','Error')|Out-Null}finally{$check.Enabled=$true}})
$deploy.Add_Click({
  try {
    if($script:mode -eq 'unknown'){throw '请先执行 SSH 只读检查。'}
    if(!(CheckDirty)){Log '已取消；本地改动未触碰。';return}
    $selected=if($docker.Checked){'docker-blue-green'}else{'systemd'}
    if($script:mode -eq 'ambiguous'){throw 'Docker 应用和 systemd 同时 active，状态不明确；已安全阻止。'}
    if($script:mode -eq 'none'){throw '未发现 active 应用，拒绝擅自启动或停止服务。'}
    if($selected -ne $script:mode){throw "当前启动器仅支持同模式更新；跨模式迁移（依赖验证、停旧启新和回滚）尚未实现。当前 $script:mode，选择 $selected；为避免冲突已阻止操作。"}
    if($script:statusText -match '(?m)^MARKER=unknown$'){
      if([Windows.Forms.MessageBox]::Show('服务器没有部署模式标记；当前模式仅按 active 服务只读推断。确认继续？','确认推断状态','YesNo','Warning') -ne 'Yes'){Log '用户取消未知状态操作。';return}
    }
    if([Windows.Forms.MessageBox]::Show("确认对 $selected 执行同模式更新？`r`nDocker 使用现有双槽脚本；systemd 备份二进制后执行 reload。",'最终确认','YesNo','Question') -ne 'Yes'){Log '用户取消部署。';return}
    $deploy.Enabled=$false
    if($selected -eq 'docker-blue-green'){DeployDocker}else{DeploySystemd}
    [Windows.Forms.MessageBox]::Show('部署操作完成，请核对日志。','完成','OK','Information')|Out-Null
  } catch {
    Log $_.Exception.Message
    [Windows.Forms.MessageBox]::Show($_.Exception.Message,'部署被阻止或失败','OK','Error')|Out-Null
  } finally {$deploy.Enabled=$true}
})
[void]$form.ShowDialog()
