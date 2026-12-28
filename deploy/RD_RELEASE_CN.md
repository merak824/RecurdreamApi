# Recurdream 二开版在线更新

适用于 Linux amd64、arm64 的 systemd 单机安装。开发机只负责推送代码。服务器运行带内嵌前端的程序，保留现有 PostgreSQL、Redis 和配置。发布工作流没有 SSH 部署步骤。

## 管理员日常操作

1. 打开原有的版本菜单，点 **检查更新**。页面显示实际运行版本、自己的最新可安装版本和更新说明。手动检查绕过 20 分钟缓存。
2. 点 **立即更新**。后台重新读取 Release，核对目标版本和文件标识，按本机架构下载校验清单和程序包。核对长度、SHA-256、平台、程序自报版本及构建提交后，备份旧程序并原子替换入口。此时当前进程仍在服务，菜单显示待重启版本。刷新页面后仍可继续。
3. 点 **立即重启**。沿用内置 supervisor 的进程平滑重载，新进程就绪后旧进程排空请求。页面轮询健康状态，结合进程启动标识和登录后的运行版本接口确认生效。超过约 30 秒仍无法核实会提示重新检查。此时先检查运行版本和服务日志，避免连续重启。
4. 安装后尚未重启时，点 **恢复本地备份** 可撤销替换。重启生效后，恢复备份或从历史版本选定较旧的二开版，再点 **立即重启**。本地备份保留最近一次替换前的程序和摘要，成功恢复后消耗这份备份。远程列表从最近 100 条 Release 中选最多 3 个较旧的、适合本机的正式二开包。

**程序回退不会撤销数据库变更。** 做重要升级前保留可恢复的数据库备份。若新版迁移和旧版读写不兼容，暂停回退，先完成兼容性评估。

## 首次启用

### GitHub

- 将本次代码和新增的工作流、发布脚本、前后端文件及其依赖一起纳入受信任的 `merak824/RecurdreamApi` 默认分支 `main`。先审查本地已有改动，不要上传开发环境、配置凭据或临时构建文件。
- 启用 Actions 和 **Recurdream Linux release**。仓库策略需要允许发布任务写入 `release/rd`、创建 `rd/v*` 标签和 Release，并允许 Actions 创建 PR。保护 `main`，不授予自动合入权限。禁止未经审核的代码直接推送发布分支。
- 首次可从 `main` 手动运行。确认工作流成功并出现正式 Release。每个版本包含两个 `sub2api_<版本>_linux_<架构>.tar.gz` 和一个 `checksums.txt`。版本不带前导 `v`，例如 `0.2.33-rd.1`。标签使用 `rd/v0.2.33-rd.1`，避开原仓库的 `v*` 镜像工作流。
- 如果 GitHub 限制了写入工作流文件或分支，先检查具体拒绝原因和仓库规则。不要通过关闭保护或强制覆盖分支解决。自动合并会保留主分支的 Actions 定义，工作流文件的上游改动由维护者单独审查。

### 服务器

首次需要安装一次包含本更新器的二开 Release。旧版直接使用上游安装脚本可能丢失二开功能。下面按已有 systemd 安装说明，路径以 [sub2api.service](sub2api.service) 为例。若原环境是容器，先单独规划数据、配置、反向代理和端口迁移，避免两套服务同时访问生产资源。

1. 核对服务的用户、入口、工作目录和数据库连接。备份原二进制、配置和数据库。按安装脚本将程序归属设为服务用户，该用户应能在程序所在目录创建文件、建立硬链接、替换入口。使用本地可执行文件系统，预留下载、解压和备份空间。保留内置 supervisor，勿设置 `SUB2API_NO_SUPERVISOR=1`。
2. 从自有 Release 下载本机架构的压缩包和 `checksums.txt`，在空的临时目录里核对。以下示例使用 amd64，改成实际版本和架构。核验 GitHub 资产摘要、清单中的提交以及命令输出，任一不符即停止。

```bash
set -euo pipefail
version=0.2.33-rd.1
arch=amd64
file="sub2api_${version}_linux_${arch}.tar.gz"
sha256sum -c --ignore-missing checksums.txt
test -s "$file"
grep -F "  $file" checksums.txt | sha256sum -c -
tar -xzf "$file" sub2api
commit="$(awk '$1=="#" && $2=="commit" {print $3}' checksums.txt)"
[[ "$commit" =~ ^[0-9a-f]{40}$ ]]
./sub2api -version 2>&1 | grep -F "Sub2API $version (commit: $commit,"
./sub2api -graceful-check | grep -Fx sub2api-graceful-v1
```

3. 将已核验程序安装到 systemd 的实际入口。确认 `User=sub2api`、`WorkingDirectory=/opt/sub2api`、`ExecStart=/opt/sub2api/sub2api` 和 `ReadWritePaths=/opt/sub2api` 与现场一致。首次切换保留独立恢复副本，可在维护窗口重启一次并检查 `/health`、后台运行版本、登录和一次真实业务请求。
4. 公共仓库通常无需配置令牌。私有仓库通过 systemd 的受限 `EnvironmentFile` 注入现有变量 `UPDATE_GITHUB_TOKEN`，仅授权读取本仓库内容。不要把令牌放进仓库、前端或命令行。放行 GitHub API 及资产下载的 HTTPS 访问。反向代理需要允许大文件下载期间的更新请求持续完成，后端上限为 15 分钟。
5. 首次上线后再发布一个小修订，按上面的三个按钮做一次完整升级，核实旧连接排空、版本切换和回退。之后正常操作无需开发机常开，也无需逐次登录服务器。

## 发布、失败和恢复

- [工作流](../.github/workflows/rd-release.yml) 每小时第 17 分钟、推送 `main` 或手动触发。同一时间只运行一轮。取 `Wei-Shaw/sub2api` 的正式版标签，校对标签与源码版本，基于上次发布分支依次合并主分支和该标签。仅 `backend/cmd/server/VERSION` 冲突自动处理，业务冲突中止。先在主分支人工解决冲突，再重跑。
- [版本和发布脚本](../.github/release-tools/rd_release.py) 按数字比较，基线不变时修订号加一，升级基线后从 `rd.1` 开始。没有实际变动就跳过，同步 PR 合并后不会循环发版。若尚无二开正式版且上游仍为 `0.2.32`，当前源码 `0.2.32-rd.1` 会生成 `0.2.32-rd.2`。
- 只读任务运行前端和后端单元测试、Linux 平滑重载测试、数据库验证、内嵌前端构建和包校验。发布任务使用受信任主分支的脚本核对候选提交、分支头和两份程序包，仅推进发布分支。草稿上传完整并与本地摘要一致后才转正式。已发布的版本不会被覆盖。
- 发布完成后创建或复用 `release/rd → main` 的 PR，建议使用 merge commit 保留历史。PR 创建失败可以单独重试。下轮检查发现缺失的 PR 也会补建。若上传中断，重新运行可续传同一提交的缺失资产。已有草稿提交或文件摘要不符时会中止，先人工核对草稿。
- [迁移验证](../.github/release-tools/rd_migrations.go) 在临时 PostgreSQL 16 上依次运行前版、候选版、前版的迁移逻辑，再用空库运行候选版。首次没有发布历史时以前一份主分支源码作为基线。检查旧迁移是否被改写或删除、新增 SQL 中的高风险操作和既有表列的兼容性。无法据此保证生产存量数据、约束、触发器和所有业务语义均兼容。
- 合并、测试或打包失败不会在服务器执行任何操作。服务器更新中途断网时，先点检查更新确认是否待重启。若新进程启动失败且旧进程仍在服务，可恢复本地备份。若服务已经不可用，使用首次保留的独立备份，结合 systemd 日志进行人工恢复。

## Windows 手动应急入口

日常使用后台版本菜单。若后台无法完成安装且原服务仍健康，可在 Windows 双击 [Open-ProjectDeployment.cmd](Open-ProjectDeployment.cmd)。仅支持已按 [sub2api.service](sub2api.service) 配置的现有单机服务。此工具无法给空服务器做首次安装，也不会迁移数据库。

1. 先检查备份，暂停后台更新，核对本地 SSH 别名 `merak-server` 的目标和已信任的主机密钥。Windows 需有 OpenSSH、Git、pnpm、Go 和项目依赖。服务器需能非交互执行所需的 sudo 命令，具备 Bash、curl、pgrep、flock 与 GNU coreutils。窗口打开时不会连接。
2. 选择 **只读检查服务器**。检查活动服务、用户 `sub2api`、工作目录、执行入口及其归属、USR2 重载命令、进程能力、实际 worker、架构及 `127.0.0.1:8080/health` 的启动标识。服务路径、端口或用户不符时停止，先按现场情况复核配置。若后台已经显示待重启，先完成重启或恢复备份。
3. 选择 **重新检查并应急部署**。核对版本、提交和本地未提交改动，确认后才会在本机构建前端并从 `backend` 编译。未提交改动会进入构建，显示的 Git 提交仅标记基线。正式版本以 Actions 的产物为准。
4. 工具只上传单个程序。服务器临时执行 [校验和替换脚本](systemd-emergency.sh)，重新核对服务状态、上传摘要、版本、提交及重载能力，创建独立的 `sub2api.launcher-backup-时间戳`，同目录原子替换并执行 reload。确认健康响应、启动标识变化、新 worker 使用的可执行文件与已校验的构建一致后才报告成功。
5. 替换后重载或核对失败会尝试恢复独立备份，重新加载并验证。连接中断、断电或出现 `RESTORE UNCONFIRMED` 时不可假设已恢复。核对 systemd 日志、健康状态、程序和备份，必要时在维护窗口从已核实的备份恢复。应急备份与后台的 `.backup` 分开保留。

## 支付保护与备份

- 若使用 [Nginx 支付回调保护](payguard/nginx-sub2api.conf)，将 [backend.inc](payguard/backend.inc) 安装为 `/etc/nginx/sub2api/backend.inc`。默认转发到 `127.0.0.1:8080`，按实际的 Nginx 网络环境编辑这一条 server 地址。配置放在 http 上下文中，保留站点域名、TLS 和可信代理设置。核对回调限流、请求大小与来源 IP，执行 `nginx -t` 通过后再重载。
- `payguard-guard.service` 从 `/var/log/nginx/sub2api-payguard.log` 读取专用回调记录，格式只包含时间、方法、路径、状态码和来源 IP。确保可用并配置日志轮转，巡检同时读取当期和上一次未压缩日志。已有容器日志模式可在 `/etc/sub2api/payguard.env` 将 `PAYGUARD_ACCESS_LOG` 设为空。
- 巡检和对账保留原 `sub2api-postgres` 数据库容器作为默认值。若数据库也由宿主机管理，在上述受限环境文件中设置 `PAYGUARD_PG_CONTAINER=` 并按现场设置 libpq 的 PGHOST、PGPORT、PGUSER、PGDATABASE、PGPASSFILE。先验证只读查询和日志读取。保留原有脚本目录和定时器，不把凭据写入源码。
- [原备份脚本](backup-recurdream.sh) 仍按现有数据库容器和数据目录运行。首次切换前核实现场路径和恢复能力，将 `/opt/sub2api` 的配置、程序及独立数据库备份纳入恢复计划。

开发构建和容器内的应用只允许查看自有正式二开版本。在线替换需要启用内置平滑重载的 Linux amd64 或 arm64 二开 release 程序。
