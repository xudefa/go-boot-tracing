# go-boot-tracing 项目代码规范

## 1. 总体原则

### 1.1 设计哲学
- **清晰优于巧妙**：代码应该易于理解和维护
- **简单优于复杂**：优先选择简单直接的实现方式
- **可读性第一**：代码首先是给人阅读的，其次才是给机器执行的
- **接口解耦**：core 包不引入外部依赖，仅使用 Go 标准库

### 1.2 代码质量要求
- 所有代码必须通过静态检查（golangci-lint）
- 重要功能必须有单元测试覆盖
- 关键逻辑需要有充分的注释说明

## 2. 命名规范

### 2.1 包命名
- 包名全部小写
- 多个单词用连字符连接（如 `go-boot-tracing`）
- 除 `main` 包外，其他包名应与最内层目录名保持一致
- 核心包名采用简洁语义化命名（如 `core`, `opentelemetry`, `autoconfig`）

### 2.2 标识符命名
- **导出标识符**：大写驼峰（`TracerProvider`, `SpanContext`, `GetTracer`）
- **非导出标识符**：小写驼峰（`tracerProvider`, `spanContext`, `getTracer`）
- **常量**：使用驼峰命名（`SpanStatusOK`, `DefaultSamplingRatio`），避免使用全大写下划线
- **测试函数**：`TestFunctionName_Condition_ExpectedBehavior`
- **错误变量**：以 `Err` 前缀（`ErrInvalidEndpoint`, `ErrSamplingOutOfRange`）
- **接口命名**：
  - 简单接口以 `er` 后缀（`Tracer`, `Carrier`）
  - 功能性接口以功能描述命名（`Span`, `SpanContext`, `TracerProvider`）

### 2.3 文件命名
- Go源文件使用小写蛇形命名（`tracer.go`, `span_context.go`）
- 测试文件以 `_test.go` 结尾
- 配置文件使用 `.yaml` 或 `.json` 扩展名

## 3. 代码结构与组织

### 3.1 目录结构
```
go-boot-tracing/
├── core/               # 核心追踪接口定义
│   ├── tracer.go       # Tracer, Span, TracerProvider 接口
│   └── propagation.go  # 上下文传播和 HTTP 追踪工具
├── opentelemetry/      # OpenTelemetry 实现
│   └── provider.go     # TracerProvider 和 Span 实现
├── autoconfig/         # 自动配置
│   └── autoconfig.go   # 基于条件的自动注册
├── README.md
├── AGENTS.md
├── CODING_STYLE.md
├── CONTRIBUTING.md
├── LICENSE
└── go.mod
```

### 3.2 包内文件组织
- `package` 声明后是包级别的文档注释
- 常量定义
- 类型定义（struct, interface, type alias）
- 变量声明
- 公共函数
- 私有函数
- 方法定义（按接收者分组）

### 3.3 导入规范
```go
import (
    // 标准库
    "context"
    "fmt"
    "net/http"

    // 第三方库
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/trace"

    // 项目内部包
    "github.com/xudefa/go-boot-tracing/core"
)
```

## 4. 注释与文档

### 4.1 注释语言
- 使用中文注释，保持国际化友好
- 重点注释应说明"为什么这样做"而不是"做了什么"

### 4.2 包注释
```go
// Package core 提供分布式追踪的抽象接口，支持接入 OpenTelemetry 等追踪系统。
//
// # 核心接口
//
//   - Tracer: 追踪器，负责创建和管理 Span
//   - Span: 追踪跨度，记录操作的时间范围和元数据
//   - SpanContext: 跨度的上下文信息（TraceID、SpanID）
//   - TracerProvider: 追踪器提供者，支持生命周期管理
//
// 内置 NoopTracer / NoopSpan 默认实现，避免空指针问题。
package core
```

### 4.3 类型和函数注释
```go
// Tracer 追踪器接口
//
// 负责创建和管理 Span，是分布式追踪的核心组件。
//
// 使用示例：
//
//	tracer := core.GetTracer("my-service")
//	ctx, span := tracer.Start(context.Background(), "operation")
//	defer span.End()
//	span.SetAttribute("key", "value")
type Tracer interface {
    Start(ctx context.Context, spanName string, opts ...SpanOption) (context.Context, Span)
    CurrentSpan(ctx context.Context) Span
    Finish()
}
```

### 4.4 行内注释
- 对于复杂的逻辑，使用行内注释解释原因
- 使用 TODO、FIXME、NOTE 等标记特殊注释
- 重要决策的权衡考虑应有注释说明

## 5. 代码风格

### 5.1 行长度
- 无严格的行长度限制，但超过 ~120 字符时应考虑换行
- 函数调用超过 4 个参数时，每个参数独占一行

```go
// Good
ctx, span := tracer.Start(ctx, "operation",
    core.WithSpanKind(core.SpanKindServer),
    core.WithAttribute("http.method", method),
    core.WithAttribute("http.target", target),
)

// Avoid
ctx, span := tracer.Start(ctx, "operation", core.WithSpanKind(core.SpanKindServer), core.WithAttribute("http.method", method), core.WithAttribute("http.target", target))
```

### 5.2 变量声明
- 非零值使用短变量声明 `:=`
- 零值初始化使用 `var`
- 切片和映射必须初始化，不允许为 nil

```go
var count int              // 零值，使用 var
name := "default"          // 非零值，使用 :=
attrs := []Attribute{}     // 初始化为空切片，非 nil
m := map[string]any{}      // 初始化为空映射，非 nil
```

### 5.3 控制流
- 优先处理错误和边界条件（早期返回）
- 消除不必要的 `else`
- 复杂条件提取为命名布尔变量

```go
// Good - 早期返回
func processSpan(span Span) error {
    if span == nil {
        return errors.New("span is nil")
    }
    
    if !span.IsValid() {
        return errors.New("invalid span")
    }
    
    span.End()
    return nil
}

// Good - 命名布尔变量
isServerError := statusCode >= 500
isClientError := statusCode >= 400 && statusCode < 500
isSuccess := statusCode >= 200 && statusCode < 300
if isServerError {
    span.SetStatus(core.SpanStatusError)
} else if isClientError {
    span.SetStatus(core.SpanStatusUnset)
} else {
    span.SetStatus(core.SpanStatusOK)
}
```

### 5.4 函数设计
- 函数应简短专注，单一职责
- 参数不超过 4 个，超过时使用选项结构体
- `context.Context` 总是第一个参数
- 使用 `range` 迭代优于索引循环

## 6. 错误处理

### 6.1 错误处理原则
- 不忽略任何返回的错误
- 使用 `fmt.Errorf` 和 `%w` 包装错误
- 提供清晰的错误信息
- 使用哨兵错误（sentinel errors）表示框架错误

```go
var (
    ErrInvalidEndpoint = errors.New("invalid exporter endpoint")
    ErrSamplingOutOfRange = errors.New("sampling ratio out of range [0.0, 1.0]")
)

// Good - 包装错误
if err := validateEndpoint(endpoint); err != nil {
    return fmt.Errorf("endpoint validation failed: %w", err)
}
```

### 6.2 自定义错误类型
```go
type TracingConfigError struct {
    Field   string
    Message string
}

func (e *TracingConfigError) Error() string {
    return fmt.Sprintf("tracing config error on field %s: %s", e.Field, e.Message)
}
```

## 7. 泛型使用

### 7.1 泛型最佳实践
- 优先使用泛型实现类型安全的API
- 泛型约束使用具体类型而非过于宽泛的约束
- 避免过度泛型化，只在确实需要类型安全时使用

```go
// Good - 类型安全的Repository
type Repository[T any] interface {
    Save(entity T) error
    FindByID(id string) (T, error)
    FindAll() ([]T, error)
}

// Good - 泛型工具函数
func ZeroOf[T any]() T {
    var zero T
    return zero
}
```

## 8. 特定领域规范

### 8.1 追踪接口规范
- `Tracer` 接口必须支持 `Start`、`CurrentSpan`、`Finish` 方法
- `Span` 接口必须支持 `End`、`SetAttribute`、`SetStatus`、`RecordError` 方法
- `TracerProvider` 接口必须支持 `Tracer`、`Shutdown` 方法
- 所有接口必须提供 Noop 默认实现

### 8.2 上下文传播规范
- 使用 `context.Context` 传递追踪上下文
- HTTP Header 传播使用 `TextMapCarrier` 接口
- 支持自定义 Carrier 实现

```go
// Good - HTTP Header 传播
carrier := core.NewHTTPHeadersCarrier(r.Header)
ctx := core.ExtractTraceContext(context.Background(), carrier)

// Good - 注入追踪上下文
carrier := core.NewHTTPHeadersCarrier(req.Header)
core.InjectTraceContext(ctx, carrier)
```

### 8.3 函数式选项模式
```go
// Good - Span 创建选项
ctx, span := tracer.Start(ctx, "operation",
    core.WithSpanKind(core.SpanKindServer),
    core.WithAttribute("http.method", "GET"),
    core.WithAttribute("http.target", "/users"),
)
```

## 9. 测试规范

### 9.1 测试命名
- 表格驱动测试：`TestFunctionName_TableDriven`
- 边界条件测试：`TestFunctionName_BoundaryCondition_ExpectedBehavior`
- 集成测试：`TestIntegration_Scenario_ExpectedBehavior`

### 9.2 测试结构
```go
func TestTracer_StartSpan(t *testing.T) {
    tests := []struct {
        name        string
        spanName    string
        opts        []core.SpanOption
        expectError bool
    }{
        {
            name:     "basic span creation",
            spanName: "test-operation",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tracer := core.GetTracer("test")
            ctx, span := tracer.Start(context.Background(), tt.spanName, tt.opts...)
            
            assert.NotNil(t, span)
            assert.NotNil(t, ctx)
            
            span.End()
        })
    }
}
```

## 10. 代码审查清单

### 10.1 功能正确性
- [ ] 逻辑正确，边界条件处理得当
- [ ] 错误处理完善，没有忽略错误
- [ ] 并发安全，正确使用同步原语

### 10.2 代码质量
- [ ] 代码清晰易懂，符合命名规范
- [ ] 无冗余代码，遵循 DRY 原则
- [ ] 注释恰当，解释复杂逻辑

### 10.3 性能考虑
- [ ] 无明显性能瓶颈
- [ ] 内存分配合理
- [ ] 循环和递归使用得当

### 10.4 安全性
- [ ] 输入验证充分
- [ ] 无安全漏洞风险
- [ ] 敏感信息妥善处理