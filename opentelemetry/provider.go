// Package opentelemetry 提供基于 OpenTelemetry 的分布式追踪实现。
//
// 实现了 go-boot-tracing/core 定义的 Tracer、Span、TracerProvider 接口，
// 支持 OTLP HTTP 导出、上下文传播、采样等功能。
//
// # 使用示例
//
//	provider, _ := opentelemetry.NewTracerProvider(opentelemetry.Config{
//	    ServiceName: "my-service",
//	    Endpoint:    "localhost:4318",
//	})
//	core.SetTracerProvider(provider)
package opentelemetry

import (
	"context"
	"fmt"

	"github.com/xudefa/go-boot-tracing/core"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// Config OpenTelemetry 追踪配置
type Config struct {
	// ServiceName 服务名称
	ServiceName string
	// ServiceVersion 服务版本
	ServiceVersion string
	// Environment 环境名称（dev/staging/prod）
	Environment string
	// Endpoint OTLP 导出端点（不含协议和路径，如 localhost:4318）
	Endpoint string
	// Insecure 是否使用不安全连接（HTTP）
	Insecure bool
	// SamplingRatio 采样率 (0.0-1.0)
	SamplingRatio float64
	// Headers 导出请求头
	Headers map[string]string
}

// TracerProvider OpenTelemetry 追踪器提供者
type TracerProvider struct {
	config   Config
	provider *sdktrace.TracerProvider
}

// NewTracerProvider 创建 OpenTelemetry TracerProvider
//
// 根据配置创建 OTLP HTTP 导出器、资源、采样器，
// 并初始化 TracerProvider。
func NewTracerProvider(cfg Config) (*TracerProvider, error) {
	ctx := context.Background()

	// 创建 OTLP HTTP 导出器
	opts := []otlptracehttp.Option{
		otlptracehttp.WithEndpoint(cfg.Endpoint),
	}
	if cfg.Insecure {
		opts = append(opts, otlptracehttp.WithInsecure())
	}
	if len(cfg.Headers) > 0 {
		opts = append(opts, otlptracehttp.WithHeaders(cfg.Headers))
	}

	exporter, err := otlptracehttp.New(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create exporter: %w", err)
	}

	// 创建资源
	resOpts := []resource.Option{
		resource.WithAttributes(
			semconv.ServiceName(cfg.ServiceName),
		),
	}
	if cfg.ServiceVersion != "" {
		resOpts = append(resOpts, resource.WithAttributes(
			semconv.ServiceVersion(cfg.ServiceVersion),
		))
	}
	if cfg.Environment != "" {
		resOpts = append(resOpts, resource.WithAttributes(
			attribute.String("deployment.environment", cfg.Environment),
		))
	}

	res, err := resource.New(ctx, resOpts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// 创建采样器
	sampler := sdktrace.NeverSample()
	if cfg.SamplingRatio > 0 {
		sampler = sdktrace.TraceIDRatioBased(cfg.SamplingRatio)
	}

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler),
	)

	// 设置全局传播器
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return &TracerProvider{
		config:   cfg,
		provider: provider,
	}, nil
}

// Tracer 创建指定名称的 Tracer
func (p *TracerProvider) Tracer(name string) core.Tracer {
	return &tracer{
		tracer: p.provider.Tracer(name),
	}
}

// Shutdown 关闭 TracerProvider，释放资源
func (p *TracerProvider) Shutdown(ctx context.Context) error {
	if err := p.provider.Shutdown(ctx); err != nil {
		return fmt.Errorf("failed to shutdown tracer provider: %w", err)
	}
	return nil
}

// Flush 刷新所有未发送的 Span
func (p *TracerProvider) Flush(ctx context.Context) error {
	if err := p.provider.ForceFlush(ctx); err != nil {
		return fmt.Errorf("failed to flush tracer provider: %w", err)
	}
	return nil
}

// tracer OpenTelemetry Tracer 实现
type tracer struct {
	tracer oteltrace.Tracer
}

// Start 创建并启动一个新 Span
func (t *tracer) Start(ctx context.Context, spanName string, opts ...core.SpanOption) (context.Context, core.Span) {
	// 转换 core.SpanOption 到 oteltrace.SpanStartOption
	config := &core.SpanConfig{}
	for _, opt := range opts {
		opt(config)
	}

	var otelOpts []oteltrace.SpanStartOption
	if config.Kind != core.SpanKindUnspecified {
		otelOpts = append(otelOpts, oteltrace.WithSpanKind(toOTelSpanKind(config.Kind)))
	}
	if len(config.Attributes) > 0 {
		attrs := make([]attribute.KeyValue, 0, len(config.Attributes))
		for k, v := range config.Attributes {
			attrs = append(attrs, toOTelAttribute(k, v))
		}
		otelOpts = append(otelOpts, oteltrace.WithAttributes(attrs...))
	}

	ctx, span := t.tracer.Start(ctx, spanName, otelOpts...)
	spanWrapper := &spanImpl{span: span}
	return core.SetSpanToContext(ctx, spanWrapper), spanWrapper
}

// CurrentSpan 获取当前上下文中的 Span
func (t *tracer) CurrentSpan(ctx context.Context) core.Span {
	span := core.SpanFromContext(ctx)
	if span != nil {
		return span
	}
	return &core.NoopSpan{}
}

// Finish 空操作
func (t *tracer) Finish() {}

// spanImpl OpenTelemetry Span 实现
type spanImpl struct {
	span oteltrace.Span
}

// End 结束 Span
func (s *spanImpl) End() {
	s.span.End()
}

// AddEvent 向 Span 添加事件
func (s *spanImpl) AddEvent(name string, opts ...core.EventOption) {
	config := &core.EventConfig{}
	for _, opt := range opts {
		opt(config)
	}
	var attrs []attribute.KeyValue
	if len(config.Attributes) > 0 {
		attrs = make([]attribute.KeyValue, 0, len(config.Attributes))
		for k, v := range config.Attributes {
			attrs = append(attrs, toOTelAttribute(k, v))
		}
	}
	s.span.AddEvent(name, oteltrace.WithAttributes(attrs...))
}

// SetAttribute 设置 Span 属性
func (s *spanImpl) SetAttribute(key string, value any) {
	s.span.SetAttributes(toOTelAttribute(key, value))
}

// GetAttributes 返回 nil（OpenTelemetry 不支持直接获取属性）
func (s *spanImpl) GetAttributes() map[string]any {
	return nil
}

// RecordError 记录错误信息
func (s *spanImpl) RecordError(err error) {
	if err != nil {
		s.span.RecordError(err)
	}
}

// SetError 设置错误状态
func (s *spanImpl) SetError(err error) {
	if err != nil {
		s.span.RecordError(err)
		s.span.SetStatus(codes.Error, err.Error())
	}
}

// SetStatus 设置 Span 状态码
func (s *spanImpl) SetStatus(code core.SpanStatusCode) {
	switch code {
	case core.SpanStatusOK:
		s.span.SetStatus(codes.Ok, "")
	case core.SpanStatusError:
		s.span.SetStatus(codes.Error, "")
	case core.SpanStatusCanceled:
		s.span.SetStatus(codes.Error, "canceled")
	default:
		s.span.SetStatus(codes.Unset, "")
	}
}

// SpanContext 获取 Span 上下文信息
func (s *spanImpl) SpanContext() core.SpanContext {
	sc := s.span.SpanContext()
	return core.SpanContext{
		TraceID:    sc.TraceID().String(),
		SpanID:     sc.SpanID().String(),
		TraceFlags: byte(sc.TraceFlags()),
	}
}

// GetTraceID 获取 TraceID
func (s *spanImpl) GetTraceID() string {
	return s.span.SpanContext().TraceID().String()
}

// GetSpanID 获取 SpanID
func (s *spanImpl) GetSpanID() string {
	return s.span.SpanContext().SpanID().String()
}

// toOTelSpanKind 转换 core.SpanKind 到 oteltrace.SpanKind
func toOTelSpanKind(kind core.SpanKind) oteltrace.SpanKind {
	switch kind {
	case core.SpanKindInternal:
		return oteltrace.SpanKindInternal
	case core.SpanKindServer:
		return oteltrace.SpanKindServer
	case core.SpanKindClient:
		return oteltrace.SpanKindClient
	case core.SpanKindProducer:
		return oteltrace.SpanKindProducer
	case core.SpanKindConsumer:
		return oteltrace.SpanKindConsumer
	default:
		return oteltrace.SpanKindUnspecified
	}
}

// toOTelAttribute 将任意类型值转换为 OpenTelemetry 属性
//
// 根据值的实际类型选择最合适的 attribute.KeyValue 类型，
// 避免所有值都被转为字符串。
func toOTelAttribute(key string, value any) attribute.KeyValue {
	switch v := value.(type) {
	case bool:
		return attribute.Bool(key, v)
	case int:
		return attribute.Int(key, v)
	case int64:
		return attribute.Int64(key, v)
	case float64:
		return attribute.Float64(key, v)
	case string:
		return attribute.String(key, v)
	default:
		return attribute.String(key, fmt.Sprintf("%v", v))
	}
}

// OTelPropagator OpenTelemetry 上下文传播器实现
type OTelPropagator struct{}

// Extract 从 carrier 中提取追踪上下文
func (p *OTelPropagator) Extract(ctx context.Context, carrier core.TextMapCarrier) context.Context {
	return otel.GetTextMapPropagator().Extract(ctx, &otelCarrier{carrier: carrier})
}

// Inject 将追踪上下文注入到 carrier
func (p *OTelPropagator) Inject(ctx context.Context, carrier core.TextMapCarrier) {
	otel.GetTextMapPropagator().Inject(ctx, &otelCarrier{carrier: carrier})
}

// otelCarrier 适配 core.TextMapCarrier 到 otel propagation.TextMapCarrier
type otelCarrier struct {
	carrier core.TextMapCarrier
}

// Get 获取值
func (c *otelCarrier) Get(key string) string {
	return c.carrier.Get(key)
}

// Set 设置值
func (c *otelCarrier) Set(key string, value string) {
	c.carrier.Set(key, value)
}

// Keys 获取所有键
func (c *otelCarrier) Keys() []string {
	return c.carrier.Keys()
}
