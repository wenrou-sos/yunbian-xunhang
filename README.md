# 云边巡航

云边巡航是面向园区、工厂和边缘计算运维团队的 IoT 设备配置发布与状态治理平台。它管理配置审批、设备能力校验、分批发布、环境事件暂停、命令重试、设备回报和配置漂移，而不是普通设备台账或展示型报表。

## 主要能力

- 设备配置采用不可变版本，提交人和审批人必须分离。
- 发布目标在准备阶段冻结，支持多批次、观察窗口、失败阈值、暂停、恢复和按设备稳定版本回滚。
- 设备命令使用持久化幂等键、有限重试和可过期租约。
- 环境风险事件和过期遥测数据能够阻止发布或暂停批次。
- 离线设备恢复后自动比较期望版本并创建补偿命令。
- 周期扫描发现配置漂移，支持确认、临时接受和修复。
- 田间观测执行物理范围和质量校验，并产生低电量、异常水流等告警。
- 按地块本地日期核算每日用水安全预算。
- 中文运营前端直接操作真实 API，适配桌面和移动视口。

## 环境要求

- Go 1.23 或更高版本
- 不依赖外部数据库或前端构建工具

## 快速运行

```powershell
go run ./cmd/server
```

打开 `http://127.0.0.1:8080`。首次启动会写入一组中文演示数据，包括三块田、十二台控制器、已批准策略和三批次待启动发布。

健康检查：

```powershell
Invoke-RestMethod http://127.0.0.1:8080/healthz
Invoke-RestMethod http://127.0.0.1:8080/readyz
```

## 配置

复制 `.env.example` 中需要的值到运行环境。程序直接读取环境变量，不自动加载 `.env` 文件。

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `YUNBIAN_ADDR` | `127.0.0.1:8080` | HTTP 监听地址 |
| `YUNBIAN_DATA_PATH` | `./data/yunbian.json` | JSON 快照路径 |
| `YUNBIAN_LOG_LEVEL` | `info` | 日志级别 |
| `YUNBIAN_WORKER_INTERVAL` | `2s` | 后台任务检查间隔 |
| `YUNBIAN_SEED_DEMO` | `true` | 空仓储是否创建演示数据 |

## 测试与质量检查

```powershell
gofmt -w ./cmd ./internal
go test ./... -count=1
go vet ./...
go build ./...
```

## 数据与持久化

开发环境使用一个带模式版本的 JSON 快照。每次写事务先复制当前状态，业务变更和审计事件一起完成，再写入同目录临时文件并原子替换当前快照。保存失败不会污染原文件。应用启动时执行模式校验和迁移；高于当前支持版本的数据会拒绝启动。

`data/` 已加入 `.gitignore`。不要提交运行数据库、`.env`、二进制文件或构建缓存。

## HTTP API

API 前缀为 `/api/v1`，统一使用 JSON。主要资源包括：

- `/farms`、`/fields`、`/devices`
- `/templates` 与版本提交、审批操作
- `/rollouts` 与启动、暂停、恢复、推进、回滚操作
- `/weather-events`、`/drifts`、`/schedules`
- `/observations`、`/alerts`
- `/dashboard`、`/audit-events`

写操作可使用 `X-Actor` 记录操作人；状态更新可使用 `If-Match` 提交资源修订号。错误结构示例：

```json
{"error":{"code":"invalid_state","message":"只有已准备发布可以启动"}}
```

## 架构

- `internal/domain`：业务实体、不变量、状态机和安全决策。
- `internal/app`：跨实体用例、事务边界和审计编排。
- `internal/store`：仓储契约、事务快照、文件持久化与迁移。
- `internal/worker`：命令派发、漂移扫描、离线判断和灌溉调度。
- `internal/httpapi`：HTTP 契约、请求校验、错误映射与嵌入式前端。
- `internal/gateway`：设备网关边界和确定性本地模拟器。

完整产品流程、状态转换、失败行为和测试计划见 `docs/project-design.md`。

## 容器运行

```powershell
docker build -t yunbian-xunhang .
docker run --rm -p 8080:8080 -v yunbian-data:/app/data yunbian-xunhang
```

镜像不包含架构相关二进制，Docker 会针对构建平台生成对应 Go 可执行文件。

### 国内镜像与 linux/arm64 验证

Dockerfile 和 CI 默认通过 DaoCloud 容器镜像代理及 `goproxy.cn` 构建。CI 会构建 `linux/arm64` 镜像并检查最终镜像的平台元数据；验证过程不会向镜像仓库推送内容。

在已启用 Buildx 的 Docker 环境中可本地复现：

```bash
docker buildx build \
  --platform linux/arm64 \
  --build-arg GO_IMAGE=docker.m.daocloud.io/library/golang:1.27-alpine \
  --build-arg RUNTIME_IMAGE=docker.m.daocloud.io/library/alpine:3.22 \
  --build-arg GOPROXY=https://goproxy.cn,direct \
  --tag yunbian-xunhang:arm64 \
  --load \
  .
```

不依赖 Docker 时，也可以直接验证静态 ARM64 可执行文件：

```powershell
$env:GOPROXY = "https://goproxy.cn,direct"
$env:CGO_ENABLED = "0"
$env:GOOS = "linux"
$env:GOARCH = "arm64"
go build -trimpath -o build/yunbian-xunhang-linux-arm64 ./cmd/server
```

`GO_IMAGE`、`RUNTIME_IMAGE` 与 `GOPROXY` 都可以通过 Docker 构建参数覆盖，以便在不同网络环境中切换镜像服务。
