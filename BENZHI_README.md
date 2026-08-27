基于 Go 实现的 IoT 配置发布 Web 项目，一款面向边缘设备运维的控制平面服务，提供配置审批、分批发布、天气保护、调度执行与漂移治理能力。

# 云边巡航评测环境

## 构建容器

```bash
./build_benzhi_docker.sh yunbian-xunhang-benzhi linux/amd64
```

## 运行服务

```bash
go run ./cmd/server
```

## 测试与构建

```bash
go test ./... -count=1
go build ./...
```
