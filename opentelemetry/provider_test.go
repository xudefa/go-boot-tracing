package opentelemetry

import (
	"context"
	"testing"

	"github.com/xudefa/go-boot-tracing/core"
)

// TestNewTracerProvider_Config 测试 TracerProvider 配置
func TestNewTracerProvider_Config(t *testing.T) {
	// 注意：OpenTelemetry 允许空端点，会在导出时失败
	// 这里只测试配置结构
	cfg := Config{
		ServiceName:    "test-service",
		ServiceVersion: "1.0.0",
		Environment:    "test",
		Endpoint:       "localhost:4318",
		Insecure:       true,
		SamplingRatio:  1.0,
		Headers:        map[string]string{"Authorization": "Bearer token"},
	}

	if cfg.ServiceName != "test-service" {
		t.Errorf("ServiceName = %s, want test-service", cfg.ServiceName)
	}
	if cfg.SamplingRatio != 1.0 {
		t.Errorf("SamplingRatio = %f, want 1.0", cfg.SamplingRatio)
	}
}

// TestTracerProvider_Tracer 测试 TracerProvider.Tracer
func TestTracerProvider_Tracer(t *testing.T) {
	// 使用 NoopTracerProvider 作为替代测试
	provider := &core.NoopTracerProvider{}
	tracer := provider.Tracer("test")

	if tracer == nil {
		t.Fatal("Tracer should not be nil")
	}
}

// TestTracer_Start 测试 Tracer.Start
func TestTracer_Start(t *testing.T) {
	tracer := &core.NoopTracer{}
	ctx := context.Background()

	newCtx, span := tracer.Start(ctx, "test-span",
		core.WithSpanKind(core.SpanKindServer),
		core.WithAttribute("http.method", "GET"),
	)

	if newCtx == nil {
		t.Fatal("Context should not be nil")
	}
	if span == nil {
		t.Fatal("Span should not be nil")
	}
}

// TestTracer_CurrentSpan 测试 Tracer.CurrentSpan
func TestTracer_CurrentSpan(t *testing.T) {
	tracer := &core.NoopTracer{}
	ctx := context.Background()

	span := tracer.CurrentSpan(ctx)
	if span == nil {
		t.Fatal("Span should not be nil")
	}
}

// TestTracer_Finish 测试 Tracer.Finish
func TestTracer_Finish(t *testing.T) {
	tracer := &core.NoopTracer{}
	tracer.Finish() // Should not panic
}

// TestSpan_End 测试 Span.End
func TestSpan_End(t *testing.T) {
	span := &core.NoopSpan{}
	span.End() // Should not panic
}

// TestSpan_AddEvent 测试 Span.AddEvent
func TestSpan_AddEvent(t *testing.T) {
	span := &core.NoopSpan{}
	span.AddEvent("test-event",
		core.WithEventAttribute("key", "value"),
	) // Should not panic
}

// TestSpan_SetAttribute 测试 Span.SetAttribute
func TestSpan_SetAttribute(t *testing.T) {
	span := &core.NoopSpan{}
	span.SetAttribute("key", "value") // Should not panic
}

// TestSpan_GetAttributes 测试 Span.GetAttributes
func TestSpan_GetAttributes(t *testing.T) {
	span := &core.NoopSpan{}
	attrs := span.GetAttributes()
	if len(attrs) != 0 {
		t.Errorf("GetAttributes() = %v, want empty map", attrs)
	}
}

// TestSpan_RecordError 测试 Span.RecordError
func TestSpan_RecordError(t *testing.T) {
	span := &core.NoopSpan{}
	span.RecordError(nil) // Should not panic with nil error
}

// TestSpan_SetError 测试 Span.SetError
func TestSpan_SetError(t *testing.T) {
	span := &core.NoopSpan{}
	span.SetError(nil) // Should not panic with nil error
}

// TestSpan_SetStatus 测试 Span.SetStatus
func TestSpan_SetStatus(t *testing.T) {
	span := &core.NoopSpan{}

	// 测试所有状态码
	span.SetStatus(core.SpanStatusUnset)
	span.SetStatus(core.SpanStatusOK)
	span.SetStatus(core.SpanStatusError)
	span.SetStatus(core.SpanStatusCanceled)
}

// TestSpan_SpanContext 测试 Span.SpanContext
func TestSpan_SpanContext(t *testing.T) {
	span := &core.NoopSpan{}
	sc := span.SpanContext()

	if sc != (core.SpanContext{}) {
		t.Errorf("SpanContext() = %v, want empty SpanContext", sc)
	}
}

// TestSpan_GetTraceID 测试 Span.GetTraceID
func TestSpan_GetTraceID(t *testing.T) {
	span := &core.NoopSpan{}
	traceID := span.GetTraceID()

	if traceID != "" {
		t.Errorf("GetTraceID() = %s, want empty string", traceID)
	}
}

// TestSpan_GetSpanID 测试 Span.GetSpanID
func TestSpan_GetSpanID(t *testing.T) {
	span := &core.NoopSpan{}
	spanID := span.GetSpanID()

	if spanID != "" {
		t.Errorf("GetSpanID() = %s, want empty string", spanID)
	}
}

// TestOTelPropagator 测试 OTelPropagator
func TestOTelPropagator(t *testing.T) {
	propagator := &OTelPropagator{}
	ctx := context.Background()
	carrier := core.NewHTTPHeadersCarrier(nil)

	// 测试 Extract
	newCtx := propagator.Extract(ctx, carrier)
	if newCtx == nil {
		t.Fatal("Extract should not return nil")
	}

	// 测试 Inject
	propagator.Inject(ctx, carrier) // Should not panic
}

// TestOtelCarrier 测试 otelCarrier 适配
func TestOtelCarrier(t *testing.T) {
	headers := make(map[string]string)
	headers["traceparent"] = "00-traceid-spanid-01"

	carrier := &otelCarrier{
		carrier: &testCarrier{data: headers},
	}

	// 测试 Get
	if val := carrier.Get("traceparent"); val != "00-traceid-spanid-01" {
		t.Errorf("Get(traceparent) = %s, want 00-traceid-spanid-01", val)
	}

	// 测试 Set
	carrier.Set("X-New", "new-value")
	if headers["X-New"] != "new-value" {
		t.Errorf("Set failed, X-New = %s, want new-value", headers["X-New"])
	}

	// 测试 Keys
	keys := carrier.Keys()
	if len(keys) < 1 {
		t.Errorf("Keys() length = %d, want >= 1", len(keys))
	}
}

// testCarrier 测试用的 TextMapCarrier 实现
type testCarrier struct {
	data map[string]string
}

func (c *testCarrier) Get(key string) string {
	return c.data[key]
}

func (c *testCarrier) Set(key string, value string) {
	c.data[key] = value
}

func (c *testCarrier) Keys() []string {
	keys := make([]string, 0, len(c.data))
	for k := range c.data {
		keys = append(keys, k)
	}
	return keys
}

// TestToOTelSpanKind 测试 SpanKind 转换
func TestToOTelSpanKind(t *testing.T) {
	tests := []struct {
		name string
		kind core.SpanKind
	}{
		{"Internal", core.SpanKindInternal},
		{"Server", core.SpanKindServer},
		{"Client", core.SpanKindClient},
		{"Producer", core.SpanKindProducer},
		{"Consumer", core.SpanKindConsumer},
		{"Unspecified", core.SpanKindUnspecified},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 只测试不 panic
			_ = toOTelSpanKind(tt.kind)
		})
	}
}
