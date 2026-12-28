# Windows 本地开发环境

本机只使用一套 dev 开发环境，不另设 preview。项目说明在 [工作台项目入口](../../README.md)。
源码与 Git 仓库位于 `E:\AI Documents\projects\recurdream-api\work`，
同级的 `dev` 目录保存本机配置、脚本、运行日志、备份和发布资料。

## 启动和验证

在 PowerShell 中进入源码仓库（不是工作台项目根目录），再启动。首次启动前先核对 Docker Desktop 的 desktop-linux 上下文、原有数据卷、服务归属与端口。

~~~powershell
Set-Location 'E:\AI Documents\projects\recurdream-api\work'
& .\deploy\start-local-dev.ps1
~~~

启动器会等待 PostgreSQL、Redis 和后端健康，再启动前端；重复执行会复用现有服务。
后台启动，不弹出新的终端窗口。

| 服务 | 地址或端口 | 运行方式 |
| --- | --- | --- |
| 前端 | http://127.0.0.1:3000 | Windows Node.js / Vite |
| 后端 | http://127.0.0.1:8080 | recurdream-backend-dev |
| PostgreSQL | 127.0.0.1:5432 | recurdream-postgres-dev |
| Redis | 127.0.0.1:6379 | recurdream-redis-dev |

~~~powershell
Invoke-RestMethod http://127.0.0.1:8080/health
docker --context desktop-linux compose -f ..\dev\compose.yml ps
docker --context desktop-linux logs --tail 80 recurdream-backend-dev
~~~

前端修改由 Vite 更新。后端使用源码挂载和 go run，修改 Go 代码后运行：

~~~powershell
& ..\dev\restart-backend.ps1
~~~

前端日志在辅助目录的 logs\frontend.stdout.log 和 logs\frontend.stderr.log。
后端日志使用 docker logs 查看。

## 配置和数据

- Compose 项目名为 recurdream-dev，后端和依赖共同由辅助目录的 compose.yml 管理。
- 后端源码挂载到 /workspace/backend；Go 镜像版本由启动脚本读取 backend\go.mod。
- 前端通过 VITE_DEV_PROXY_TARGET=http://127.0.0.1:8080 访问本地后端。
- 本机环境参数保存在辅助目录的 backend.env、database.env，不要提交这些文件。
- backend\config.yaml 是现有本地配置，保留在源码目录中，不提交秘密。
- 当前 PostgreSQL 数据卷为 recurdream-dev_postgres_unified_data。
- 当前 Redis 数据卷为 recurdream-dev_redis_unified_data。
- Go 缓存使用原有的 recurdream-go-mod-cache 和 recurdream-go-build-cache。
- deploy\docker-compose.dev.yml 是上游提供的通用构建方案；本机使用上面的启动器，
  不要同时再启动第二套占用相同端口的开发服务。

## 管理员版本菜单

后端直接使用与 go.mod 匹配的 Go 镜像，仅挂载 backend 源码及原有 Go 缓存。第一次切换配置前检查旧容器和数据卷，确认归属后通过启动器让 Compose 更新后端容器，单纯重启无法刷新挂载。

**检查更新** 读取自有仓库已发布的二开安装包。本机开发和容器环境仅可查看，服务端也会拦截安装、重启及回退请求。生产操作见[在线更新指南](RD_RELEASE_CN.md)。

## 2026-12-17 合并记录

原本有两套本地数据库。此次以正在使用的那套业务数据为准，迁入新的 dev 数据卷；
原 dev 的数据库及缓存也已备份，原数据卷保留用于回退。
备份位于辅助目录的 backups\dev-unification-20261217-132910。
旧运行容器和第二套 Compose 入口在合并验证完成后退出使用。

旧开发指南中的 PostgreSQL 16 Windows 服务配置不适用于本机当前 Docker 环境。
数据库版本以 Compose 和现场容器为准，Go 版本以 backend\go.mod 为准。
服务状态、端口和路径发生变化时同步更新本文档。

## 2026-12-17 合并时的验证与既有账号状态（不是工作台迁移后的实测）

- 已验证 Windows PowerShell 启动器可重复执行，后端重启后重新通过健康检查。
- 前端首页、后端健康接口、经前端代理的公开配置接口均返回 HTTP 200。
- 迁移前后 users、accounts、api_keys、usage_logs、settings、schema_migrations 六张核心表行数一致。
- 启动参数中的初始管理员密码无法登录现有账号，不能把初始化参数当作当前登录凭据。
- 现有测试 API Key 请求模型列表时，直连后端及经过前端代理均返回余额不足。
  本次未重置账号密码、修改余额或发起收费的上游模型请求。
