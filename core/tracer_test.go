package core

import (
	"context"
	"testing"
)

// TestSpanStatusCode_Values 测试 SpanStatusCode 常量值
func TestSpanStatusCode_Values(t *testing.T) {
	tests := []struct {
		name     string
		actual   SpanStatusCode
		expected SpanStatusCode
	}{
		{"Unset", SpanStatusUnset, 0},
		{"OK", SpanStatusOK, 1},
		{"Error", SpanStatusError, 2},
		{"Canceled", SpanStatusCanceled, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.actual != tt.expected {
				t.Errorf("%s = %d, want %d", tt.name, tt.actual, tt.expected)
			}
		})
	}
}

// TestSpanKind_Values 测试 SpanKind 常量值
func TestSpanKind_Values(t *testing.T) {
	tests := []struct {
		name     string
		actual   SpanKind
		expected SpanKind
	}{
		{"Unspecified", SpanKindUnspecified, 0},
		{"Internal", SpanKindInternal, 1},
		{"Server", SpanKindServer, 2},
		{"Client", SpanKindClient, 3},
		{"Producer", SpanKindProducer, 4},
		{"Consumer", SpanKindConsumer, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.actual != tt.expected {
				t.Errorf("%s = %d, want %d", tt.name, tt.actual, tt.expected)
			}
		})
	}
}

// TestWithAttribute 测试 WithAttribute 选项
func TestWithAttribute(t *testing.T) {
	config := &SpanConfig{}
	opt := WithAttribute("key1", "value1")
	opt(config)

	if config.Attributes == nil {
		t.Fatal("Attributes should not be nil")
	}
	if config.Attributes["key1"] != "value1" {
		t.Errorf("Attributes[key1] = %v, want value1", config.Attributes["key1"])
	}
}

// TestWithAttribute_Multiple 测试多个属性
func TestWithAttribute_Multiple(t *testing.T) {
	config := &SpanConfig{}
	WithAttribute("key1", "value1")(config)
	WithAttribute("key2", 123)(config)

	if len(config.Attributes) != 2 {
		t.Errorf("Attributes length = %d, want 2", len(config.Attributes))
	}
}

// TestWithSpanKind 测试 WithSpanKind 选项
func TestWithSpanKind(t *testing.T) {
	config := &SpanConfig{}
	opt := WithSpanKind(SpanKindServer)
	opt(config)

	if config.Kind != SpanKindServer {
		t.Errorf("Kind = %d, want %d", config.Kind, SpanKindServer)
	}
}

// TestWithEventAttribute 测试 WithEventAttribute 选项
func TestWithEventAttribute(t *testing.T) {
	config := &EventConfig{}
	opt := WithEventAttribute("event_key", "event_value")
	opt(config)

	if config.Attributes == nil {
		t.Fatal("Attributes should not be nil")
	}
	if config.Attributes["event_key"] != "event_value" {
		t.Errorf("Attributes[event_key] = %v, want event_value", config.Attributes["event_key"])
	}
}

// TestNoopTracer_Start 测试 NoopTracer.Start
func TestNoopTracer_Start(t *testing.T) {
	tracer := &NoopTracer{}
	ctx := context.Background()

	newCtx, span := tracer.Start(ctx, "test-span")
	if newCtx != ctx {
		t.Error("NoopTracer.Start should return the same context")
	}
	if span == nil {
		t.Fatal("Span should not be nil")
	}
	if _, ok := span.(*NoopSpan); !ok {
		t.Error("Span should be NoopSpan")
	}
}

// TestNoopTracer_CurrentSpan 测试 NoopTracer.CurrentSpan
func TestNoopTracer_CurrentSpan(t *testing.T) {
	tracer := &NoopTracer{}
	ctx := context.Background()

	span := tracer.CurrentSpan(ctx)
	if span == nil {
		t.Fatal("Span should not be nil")
	}
	if _, ok := span.(*NoopSpan); !ok {
		t.Error("Span should be NoopSpan")
	}
}

// TestNoopTracer_Finish 测试 NoopTracer.Finish
func TestNoopTracer_Finish(t *testing.T) {
	tracer := &NoopTracer{}
	tracer.Finish() // Should not panic
}

// TestNoopSpan_Methods 测试 NoopSpan 所有方法
func TestNoopSpan_Methods(t *testing.T) {
	span := &NoopSpan{}

	// 测试所有方法不 panic
	span.End()
	span.AddEvent("test")
	span.SetAttribute("key", "value")
	span.RecordError(nil)
	span.SetError(nil)
	span.SetStatus(SpanStatusOK)

	// 测试返回值
	if attrs := span.GetAttributes(); len(attrs) != 0 {
		t.Errorf("GetAttributes() = %v, want empty map", attrs)
	}
	if sc := span.SpanContext(); sc != (SpanContext{}) {
		t.Errorf("SpanContext() = %v, want empty SpanContext", sc)
	}
	if traceID := span.GetTraceID(); traceID != "" {
		t.Errorf("GetTraceID() = %s, want empty string", traceID)
	}
	if spanID := span.GetSpanID(); spanID != "" {
		t.Errorf("GetSpanID() = %s, want empty string", spanID)
	}
}

// TestNoopTracerProvider 测试 NoopTracerProvider
func TestNoopTracerProvider(t *testing.T) {
	provider := &NoopTracerProvider{}

	tracer := provider.Tracer("test")
	if tracer == nil {
		t.Fatal("Tracer should not be nil")
	}
	if _, ok := tracer.(*NoopTracer); !ok {
		t.Error("Tracer should be NoopTracer")
	}

	ctx := context.Background()
	err := provider.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() error = %v, want nil", err)
	}
}

// TestSpanFromContext_Empty 测试从空上下文获取 Span
func TestSpanFromContext_Empty(t *testing.T) {
	ctx := context.Background()
	span := SpanFromContext(ctx)
	if span != nil {
		t.Errorf("SpanFromContext() = %v, want nil", span)
	}
}

// TestSetSpanToContext 测试设置 Span 到上下文
func TestSetSpanToContext(t *testing.T) {
	ctx := context.Background()
	span := &NoopSpan{}

	newCtx := SetSpanToContext(ctx, span)
	retrievedSpan := SpanFromContext(newCtx)

	if retrievedSpan == nil {
		t.Fatal("Retrieved span should not be nil")
	}
	if retrievedSpan != span {
		t.Error("Retrieved span should be the same as set span")
	}
}

// TestGlobalTracerProvider 测试全局 TracerProvider
func TestGlobalTracerProvider(t *testing.T) {
	// 保存原始 provider
	original := GetTracerProvider()
	defer SetTracerProvider(original)

	// 测试默认 provider
	provider := GetTracerProvider()
	if provider == nil {
		t.Fatal("Default provider should not be nil")
	}

	// 测试设置新 provider
	newProvider := &NoopTracerProvider{}
	SetTracerProvider(newProvider)

	if GetTracerProvider() != newProvider {
		t.Error("GetTracerProvider() should return the set provider")
	}
}

// TestGetTracer 测试 GetTracer
func TestGetTracer(t *testing.T) {
	// 保存原始 provider
	original := GetTracerProvider()
	defer SetTracerProvider(original)

	// 设置测试 provider
	testProvider := &NoopTracerProvider{}
	SetTracerProvider(testProvider)

	tracer := GetTracer("test-service")
	if tracer == nil {
		t.Fatal("Tracer should not be nil")
	}
}

// TestSpanContext 测试 SpanContext 结构
func TestSpanContext(t *testing.T) {
	sc := SpanContext{
		TraceID:    "trace-123",
		SpanID:     "span-456",
		TraceFlags: 1,
	}

	if sc.TraceID != "trace-123" {
		t.Errorf("TraceID = %s, want trace-123", sc.TraceID)
	}
	if sc.SpanID != "span-456" {
		t.Errorf("SpanID = %s, want span-456", sc.SpanID)
	}
	if sc.TraceFlags != 1 {
		t.Errorf("TraceFlags = %d, want 1", sc.TraceFlags)
	}
}
