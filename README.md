# go-boot-tracing

[![Go Version](https://img.shields.io/github/go-mod/go-version/xudefa/go-boot-tracing)](https://go.dev/) [![License](https://img.shields.io/github/license/xudefa/go-boot-tracing)](./LICENSE) [![Build Status](https://img.shields.io/github/actions/workflow/status/xudefa/go-boot-tracing/test.yml?branch=master)](https://github.com/xudefa/go-boot-tracing/actions) [![Go Reference](https://pkg.go.dev/badge/github.com/xudefa/go-boot-tracing.svg)](https://pkg.go.dev/github.com/xudefa/go-boot-tracing) [![Go Report Card](https://goreportcard.com/badge/github.com/xudefa/go-boot-tracing)](https://goreportcard.com/report/github.com/xudefa/go-boot-tracing)

基于 [go-boot](https://github.com/xudefa/go-boot) 的分布式追踪集成模块。提供通用的追踪接口抽象，支持 OpenTelemetry 等追踪后端，可快速集成到 gRPC、Hertz、Gin、Fasthttp 等 Web 框架中。

> 设计理念：通过接口抽象解耦追踪实现，各框架只依赖 `go-boot-tracing/core`，避免循环依赖，支持灵活替换追踪后端。

## 整体架构

```
┌───────────────────────────────────────────────────────────────────────┐
│                    go-boot ApplicationContext                         │
│  ┌───────────┐ ┌──────────────┐ ┌───────────┐ ┌───────────┐           │
│  │ Container │ │  Environment │ │ Lifecycle │ │ EventBus  │           │
│  └───────────┘ └──────────────┘ └───────────┘ └───────────┘           │
│                       ┌─────────────────────┐                         │
│                       │ AutoConfig Registry │                         │
│                       └─────────────────────┘                         │
└───────────────────────────────────────────────────────────────────────┘
                                    │
                                    ▼
                    ┌───────────────────────────────┐
                    │    go-boot-tracing Starter    │
                    │  ┌─────────────────────────┐  │
                    │  │ TracerProvider Bean     │  │
                    │  │ Tracer Bean             │  │
                    │  │ Context Propagator      │  │
                    │  │ OpenTelemetry Impl      │  │
                    │  └─────────────────────────┘  │
                    └───────────────────────────────┘
                                    │
                    ┌───────────────┼───────────────┐
                    ▼               ▼               ▼
            ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
            │ go-boot-grpc │ │go-boot-hertz │ │ go-boot-gin  │
            │  interceptor │ │  middleware  │ │  middleware  │
            └──────────────┘ └──────────────┘ └──────────────┘
```

## 目录

- [快速开始](#快速开始)
- [功能特性](#功能特性)
- [核心接口](#核心接口)
- [OpenTelemetry 集成](#opentelemetry-集成)
- [上下文传播](#上下文传播)
- [框架集成](#框架集成)
- [配置选项](#配置选项)
- [项目结构](#项目结构)
- [开发指南](#开发指南)
- [贡献](#贡献)
- [许可证](#许可证)

## 快速开始

### 安装

```bash
# 安装核心框架
go get github.com/xudefa/go-boot

# 安装追踪集成模块
go get github.com/xudefa/go-boot-tracing
```

### 最小示例

```go
package main

import (
    "context"

    "github.com/xudefa/go-boot/boot"
    "github.com/xudefa/go-boot-tracing/core"
)

func main() {
    app, err := boot.NewApplication(
        boot.WithAppName("my-tracing-app"),
        boot.WithVersion("1.0.0"),
        boot.WithProperty("tracing.enabled", "true"),
        boot.WithProperty("tracing.service.name", "my-service"),
    )
    if err != nil {
        panic(err)
    }
    defer app.Stop()

    // 获取 Tracer
    tracer := core.GetTracer("my-service")

    // 创建 Span
    ctx, span := tracer.Start(context.Background(), "my-operation")
    defer span.End()

    span.SetAttribute("operation.type", "example")

    // 启动应用
    app.Start()
    app.WaitForSignal()
}
```

### 启用 OpenTelemetry

```go
package main

import (
    "github.com/xudefa/go-boot/boot"
    "github.com/xudefa/go-boot-tracing/core"
    "github.com/xudefa/go-boot-tracing/opentelemetry"
)

func main() {
    app, err := boot.NewApplication(
        boot.WithAppName("my-tracing-app"),
        boot.WithProperty("tracing.enabled", "true"),
        boot.WithProperty("tracing.exporter.endpoint", "localhost:4318"),
        boot.WithProperty("tracing.service.name", "my-service"),
        boot.WithProperty("tracing.sampling", "0.1"),
    )
    if err != nil {
        panic(err)
    }
    defer app.Stop()

    // 手动创建 OpenTelemetry TracerProvider
    provider, err := opentelemetry.NewTracerProvider(opentelemetry.Config{
        ServiceName:   "my-service",
        Endpoint:      "localhost:4318",
        Insecure:      true,
        SamplingRatio: 0.1,
    })
    if err != nil {
        panic(err)
    }
    defer provider.Shutdown(context.Background())

    // 设置为全局 TracerProvider
    core.SetTracerProvider(provider)

    tracer := core.GetTracer("my-service")
    ctx, span := tracer.Start(context.Background(), "my-operation")
    defer span.End()

    app.Start()
    app.WaitForSignal()
}
```

## 功能特性

| 特性 | 说明 |
|------|------|
| 接口抽象 | 定义 `Tracer`、`Span`、`TracerProvider` 通用接口 |
| OpenTelemetry 集成 | 内置 OTLP HTTP 导出、上下文传播、采样 |
| 自动配置 | 通过 `tracing.enabled=true` 自动初始化 |
| 上下文传播 | 支持 HTTP Header 追踪上下文传递 |
| 框架集成 | gRPC、Hertz、Gin、Fasthttp 中间件/拦截器 |
| Noop 实现 | 内置空操作实现，避免空指针 |
| 解耦设计 | 框架只依赖 core 接口，不依赖具体实现 |

## 核心接口

### Tracer 接口

`Tracer` 是分布式追踪的核心组件，负责创建和管理 Span：

```go
type Tracer interface {
    Start(ctx context.Context, spanName string, opts ...SpanOption) (context.Context, Span)
    CurrentSpan(ctx context.Context) Span
    Finish()
}
```

**使用示例：**

```go
tracer := core.GetTracer("my-service")

// 创建 Span
ctx, span := tracer.Start(context.Background(), "database-query")
defer span.End()

// 设置属性
span.SetAttribute("db.statement", "SELECT * FROM users")
span.SetAttribute("db.rows_affected", 42)

// 记录事件
span.AddEvent("query-executed", core.WithEventAttribute("duration", "15ms"))
```

### Span 接口

`Span` 是追踪的基本单位，记录操作的时间范围和元数据：

```go
type Span interface {
    End()
    AddEvent(name string, opts ...EventOption)
    SetAttribute(key string, value any)
    GetAttributes() map[string]any
    RecordError(err error)
    SetError(err error)
    SetStatus(code SpanStatusCode)
    SpanContext() SpanContext
    GetTraceID() string
    GetSpanID() string
}
```

**Span 状态码：**

| 状态码 | 说明 |
|--------|------|
| `SpanStatusUnset` | 未设置（默认） |
| `SpanStatusOK` | 操作成功 |
| `SpanStatusError` | 操作失败 |
| `SpanStatusCanceled` | 操作取消 |

**Span 类型：**

| 类型 | 说明 |
|------|------|
| `SpanKindInternal` | 内部操作 |
| `SpanKindServer` | 服务端（接收请求） |
| `SpanKindClient` | 客户端（发起请求） |
| `SpanKindProducer` | 生产者（发送消息） |
| `SpanKindConsumer` | 消费者（接收消息） |

### TracerProvider 接口

`TracerProvider` 管理 Tracer 的生命周期：

```go
type TracerProvider interface {
    Tracer(name string) Tracer
    Shutdown(ctx context.Context) error
}
```

**全局管理：**

```go
// 设置全局 TracerProvider
core.SetTracerProvider(myProvider)

// 获取全局 TracerProvider
provider := core.GetTracerProvider()

// 获取 Tracer
tracer := core.GetTracer("my-service")
```

## OpenTelemetry 集成

### 配置方式

通过环境变量或配置文件启用 OpenTelemetry：

```yaml
# application.yml
tracing:
  enabled: true
  service:
    name: my-service
    version: 1.0.0
  environment: production
  exporter:
    endpoint: localhost:4318
    insecure: true
  sampling: 0.1
```

### 编程方式

```go
provider, err := opentelemetry.NewTracerProvider(opentelemetry.Config{
    ServiceName:    "my-service",
    ServiceVersion: "1.0.0",
    Environment:    "production",
    Endpoint:       "localhost:4318",
    Insecure:       true,
    SamplingRatio:  0.1,
    Headers: map[string]string{
        "Authorization": "Bearer xxx",
    },
})
if err != nil {
    panic(err)
}
defer provider.Shutdown(context.Background())

core.SetTracerProvider(provider)
```

### 采样配置

| 采样率 | 说明 |
|--------|------|
| `0.0` | 不采样任何追踪数据 |
| `0.1` | 采样 10% 的请求 |
| `1.0` | 采样所有请求（默认） |

## 上下文传播

### HTTP Header 传播

```go
// 服务端：从请求头提取追踪上下文
carrier := core.NewHTTPHeadersCarrier(r.Header)
ctx := core.ExtractTraceContext(context.Background(), carrier)

// 客户端：将追踪上下文注入请求头
carrier := core.NewHTTPHeadersCarrier(req.Header)
core.InjectTraceContext(ctx, carrier)
```

### 自定义 Carrier

实现 `TextMapCarrier` 接口支持自定义传播方式：

```go
type MyCarrier struct {
    data map[string]string
}

func (c *MyCarrier) Get(key string) string         { return c.data[key] }
func (c *MyCarrier) Set(key string, value string)  { c.data[key] = value }
func (c *MyCarrier) Keys() []string                { /* 返回所有 key */ }
```

### HTTP 追踪辅助函数

```go
// 服务端 Span
ctx, span := core.StartHTTPServerSpan(ctx, tracer,
    "GET /users", "GET", "/users", "localhost:8080")
defer span.End()

// 客户端 Span
ctx, span := core.StartHTTPClientSpan(ctx, tracer,
    "POST /api", "POST", "/api", "api.example.com")
defer span.End()
```

## 框架集成

### gRPC

```go
import (
    grpcserver "github.com/xudefa/go-boot-grpc/server"
    grpcclient "github.com/xudefa/go-boot-grpc/client"
    "github.com/xudefa/go-boot-tracing/core"
)

tracer := core.GetTracer("grpc")

// 服务端
server := grpcserver.New(
    grpcserver.WithAddress(":50051"),
    grpcserver.WithTracing(tracer),
)

// 客户端
client := grpcclient.New(
    grpcclient.WithAddress("localhost:50051"),
    grpcclient.WithTracing(tracer),
)
```

### Hertz

```go
import (
    "github.com/cloudwego/hertz/pkg/app/server"
    "github.com/xudefa/go-boot-hertz/middleware"
)

h := server.Default()
h.Use(middleware.HTTPServerTracingMiddleware("hertz-server"))
```

### Gin

```go
import (
    "github.com/gin-gonic/gin"
    "github.com/xudefa/go-boot-gin/middleware"
)

r := gin.Default()
r.Use(middleware.HTTPServerTracingMiddleware("gin-server"))
```

### Fasthttp

```go
import (
    "github.com/valyala/fasthttp"
    "github.com/xudefa/go-boot-fasthttp/middleware"
)

handler := middleware.HTTPServerTracingMiddleware("fasthttp-server")(myHandler)
fasthttp.ListenAndServe(":8080", handler)
```

## 配置选项

通过 `boot.WithProperty()` 或配置文件设置：

| 配置项 | 默认值 | 说明 |
|--------|--------|------|
| `tracing.enabled` | `false` | 是否启用追踪 |
| `tracing.service.name` | `go-boot-app` | 服务名称 |
| `tracing.service.version` | `""` | 服务版本 |
| `tracing.environment` | `""` | 环境名称 |
| `tracing.exporter.endpoint` | `""` | OTLP 导出端点 |
| `tracing.exporter.insecure` | `true` | 是否使用 HTTP |
| `tracing.sampling` | `1.0` | 采样率 (0.0-1.0) |

### 示例配置

```yaml
# application.yml
tracing:
  enabled: true
  service:
    name: my-service
    version: 1.0.0
  environment: production
  exporter:
    endpoint: jaeger-collector:4318
    insecure: true
  sampling: 0.5
```

## 项目结构

```
go-boot-tracing/
├── core/                     # 核心接口定义
│   ├── tracer.go             # Tracer、Span、TracerProvider 接口
│   └── propagation.go        # 上下文传播和 HTTP 追踪工具
├── opentelemetry/            # OpenTelemetry 实现
│   └── provider.go           # TracerProvider 和 Span 实现
├── autoconfig/               # 自动配置
│   └── autoconfig.go         # 基于条件的自动注册
├── README.md
├── LICENSE
└── go.mod
```

## 开发指南

### 构建

```bash
go build ./...
```

### 测试

```bash
go test ./...
go test -cover ./...       # 带覆盖率
go test -race ./...        # 数据竞争检测
```

### 代码规范

```bash
go fmt ./...
golangci-lint run
```

## 贡献

欢迎提交 Issue 和 Pull Request！详细贡献指南请参阅 [CONTRIBUTING.md](./CONTRIBUTING.md)。

## 许可证

本项目采用 MIT 许可证 — 详情请参阅 [LICENSE](./LICENSE) 文件。