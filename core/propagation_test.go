package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHTTPHeadersCarrier 测试 HTTPHeadersCarrier
func TestHTTPHeadersCarrier(t *testing.T) {
	headers := http.Header{}
	headers.Set("traceparent", "00-traceid-spanid-01")
	headers.Set("X-Custom", "value")

	carrier := NewHTTPHeadersCarrier(headers)

	// 测试 Get
	if val := carrier.Get("traceparent"); val != "00-traceid-spanid-01" {
		t.Errorf("Get(traceparent) = %s, want 00-traceid-spanid-01", val)
	}

	// 测试 Set
	carrier.Set("X-New", "new-value")
	if val := headers.Get("X-New"); val != "new-value" {
		t.Errorf("Set failed, X-New = %s, want new-value", val)
	}

	// 测试 Keys
	keys := carrier.Keys()
	if len(keys) < 2 {
		t.Errorf("Keys() length = %d, want >= 2", len(keys))
	}
}

// TestNoopPropagator 测试 NoopPropagator
func TestNoopPropagator(t *testing.T) {
	propagator := &NoopPropagator{}
	ctx := context.Background()
	carrier := NewHTTPHeadersCarrier(http.Header{})

	// 测试 Extract
	newCtx := propagator.Extract(ctx, carrier)
	if newCtx != ctx {
		t.Error("NoopPropagator.Extract should return the same context")
	}

	// 测试 Inject
	propagator.Inject(ctx, carrier) // Should not panic
}

// TestGlobalPropagator 测试全局传播器
func TestGlobalPropagator(t *testing.T) {
	// 保存原始 propagator
	original := GetPropagator()
	defer SetPropagator(original)

	// 测试默认 propagator
	propagator := GetPropagator()
	if propagator == nil {
		t.Fatal("Default propagator should not be nil")
	}

	// 测试设置新 propagator
	newPropagator := &NoopPropagator{}
	SetPropagator(newPropagator)

	if GetPropagator() != newPropagator {
		t.Error("GetPropagator() should return the set propagator")
	}
}

// TestExtractInjectTraceContext 测试追踪上下文提取和注入
func TestExtractInjectTraceContext(t *testing.T) {
	// 保存原始 propagator
	original := GetPropagator()
	defer SetPropagator(original)

	// 设置 NoopPropagator
	SetPropagator(&NoopPropagator{})

	ctx := context.Background()
	carrier := NewHTTPHeadersCarrier(http.Header{})

	// 测试 Extract
	newCtx := ExtractTraceContext(ctx, carrier)
	if newCtx == nil {
		t.Fatal("ExtractTraceContext should not return nil")
	}

	// 测试 Inject
	InjectTraceContext(ctx, carrier) // Should not panic
}

// TestHTTPStatusToSpanStatusCode 测试 HTTP 状态码转换
func TestHTTPStatusToSpanStatusCode(t *testing.T) {
	tests := []struct {
		statusCode int
		expected   SpanStatusCode
	}{
		{200, SpanStatusOK},
		{201, SpanStatusOK},
		{204, SpanStatusOK},
		{301, SpanStatusOK},
		{400, SpanStatusUnset},
		{401, SpanStatusUnset},
		{404, SpanStatusUnset},
		{499, SpanStatusUnset},
		{500, SpanStatusError},
		{502, SpanStatusError},
		{503, SpanStatusError},
	}

	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			result := HTTPStatusToSpanStatusCode(tt.statusCode)
			if result != tt.expected {
				t.Errorf("HTTPStatusToSpanStatusCode(%d) = %d, want %d",
					tt.statusCode, result, tt.expected)
			}
		})
	}
}

// TestHTTPTraceAttributes_SetAttributes 测试 HTTP 属性设置
func TestHTTPTraceAttributes_SetAttributes(t *testing.T) {
	tracer := &NoopTracer{}
	ctx := context.Background()
	_, span := tracer.Start(ctx, "test")

	attrs := &HTTPTraceAttributes{
		Method:     "GET",
		Target:     "/api/users",
		Host:       "localhost:8080",
		StatusCode: 200,
		UserAgent:  "test-client",
		ClientIP:   "127.0.0.1",
	}

	attrs.SetAttributes(span)
	// NoopSpan 不会实际存储属性，只测试不 panic
}

// TestWithHTTPAttributes 测试从 HTTP 请求创建属性
func TestWithHTTPAttributes(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/users", nil)
	req.Host = "localhost:8080"
	req.Header.Set("User-Agent", "test-client")
	req.Header.Set("X-Forwarded-For", "192.168.1.1")

	attrs := WithHTTPAttributes(req)

	if attrs.Method != "GET" {
		t.Errorf("Method = %s, want GET", attrs.Method)
	}
	if attrs.Target != "/api/users" {
		t.Errorf("Target = %s, want /api/users", attrs.Target)
	}
	if attrs.Host != "localhost:8080" {
		t.Errorf("Host = %s, want localhost:8080", attrs.Host)
	}
	if attrs.UserAgent != "test-client" {
		t.Errorf("UserAgent = %s, want test-client", attrs.UserAgent)
	}
	if attrs.ClientIP != "192.168.1.1" {
		t.Errorf("ClientIP = %s, want 192.168.1.1", attrs.ClientIP)
	}
}

// TestWithHTTPResponseAttributes 测试从 HTTP 响应创建属性
func TestWithHTTPResponseAttributes(t *testing.T) {
	attrs := WithHTTPResponseAttributes(200)

	if attrs.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", attrs.StatusCode)
	}
}

// TestStartHTTPServerSpan 测试创建服务器端 Span
func TestStartHTTPServerSpan(t *testing.T) {
	tracer := &NoopTracer{}
	ctx := context.Background()

	newCtx, span := StartHTTPServerSpan(ctx, tracer, "GET /api/users", "GET", "/api/users", "localhost:8080")

	if newCtx == nil {
		t.Fatal("Context should not be nil")
	}
	if span == nil {
		t.Fatal("Span should not be nil")
	}
}

// TestStartHTTPClientSpan 测试创建客户端 Span
func TestStartHTTPClientSpan(t *testing.T) {
	tracer := &NoopTracer{}
	ctx := context.Background()

	newCtx, span := StartHTTPClientSpan(ctx, tracer, "GET /api/users", "GET", "/api/users", "localhost:8080")

	if newCtx == nil {
		t.Fatal("Context should not be nil")
	}
	if span == nil {
		t.Fatal("Span should not be nil")
	}
}

// TestHTTPTraceMiddleware 测试 HTTP 追踪中间件
func TestHTTPTraceMiddleware(t *testing.T) {
	tracer := &NoopTracer{}
	middleware := NewHTTPTraceMiddleware(tracer)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	wrappedHandler := middleware.Middleware(handler)

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	wrappedHandler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Status code = %d, want %d", rec.Code, http.StatusOK)
	}
}

// TestGetClientIP 测试客户端 IP 获取
func TestGetClientIP(t *testing.T) {
	tests := []struct {
		name       string
		headers    map[string]string
		remoteAddr string
		expectedIP string
	}{
		{
			name: "X-Forwarded-For",
			headers: map[string]string{
				"X-Forwarded-For": "192.168.1.1, 10.0.0.1",
			},
			remoteAddr: "127.0.0.1:12345",
			expectedIP: "192.168.1.1",
		},
		{
			name: "X-Real-IP",
			headers: map[string]string{
				"X-Real-IP": "192.168.1.2",
			},
			remoteAddr: "127.0.0.1:12345",
			expectedIP: "192.168.1.2",
		},
		{
			name:       "RemoteAddr",
			headers:    map[string]string{},
			remoteAddr: "192.168.1.3:12345",
			expectedIP: "192.168.1.3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = tt.remoteAddr
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}

			ip := getClientIP(req)
			if ip != tt.expectedIP {
				t.Errorf("getClientIP() = %s, want %s", ip, tt.expectedIP)
			}
		})
	}
}
