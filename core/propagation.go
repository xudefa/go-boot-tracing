// Package core 提供追踪上下文传播和 HTTP 追踪工具。
//
// 提供 TextMapCarrier 接口用于在 HTTP Header 等载体中提取和注入追踪上下文，
// 以及 HTTP 追踪中间件和工具函数。
package core

import (
	"context"
	"net"
	"net/http"
	"strings"
)

// TextMapCarrier 文本映射载体接口，用于在 HTTP Header 等载体中提取和注入追踪上下文
type TextMapCarrier interface {
	// Get 获取指定键的值
	Get(key string) string
	// Set 设置指定键值对
	Set(key string, value string)
	// Keys 获取所有键
	Keys() []string
}

// HTTPHeadersCarrier 基于 http.Header 的 TextMapCarrier 实现
type HTTPHeadersCarrier struct {
	headers http.Header
}

// NewHTTPHeadersCarrier 创建基于 http.Header 的载体实例
func NewHTTPHeadersCarrier(headers http.Header) *HTTPHeadersCarrier {
	return &HTTPHeadersCarrier{headers: headers}
}

// Get 获取 Header 中的值
func (c *HTTPHeadersCarrier) Get(key string) string {
	return c.headers.Get(key)
}

// Set 设置 Header 值
func (c *HTTPHeadersCarrier) Set(key string, value string) {
	c.headers.Set(key, value)
}

// Keys 获取所有 Header 键
func (c *HTTPHeadersCarrier) Keys() []string {
	keys := make([]string, 0, len(c.headers))
	for k := range c.headers {
		keys = append(keys, k)
	}
	return keys
}

// TraceContextPropagator 追踪上下文传播器接口
type TraceContextPropagator interface {
	// Extract 从 carrier 中提取追踪上下文到 ctx
	Extract(ctx context.Context, carrier TextMapCarrier) context.Context
	// Inject 将 ctx 中的追踪上下文注入到 carrier
	Inject(ctx context.Context, carrier TextMapCarrier)
}

// NoopPropagator 空操作的上下文传播器
type NoopPropagator struct{}

// Extract 空操作，直接返回原始 ctx
func (n *NoopPropagator) Extract(ctx context.Context, carrier TextMapCarrier) context.Context {
	return ctx
}

// Inject 空操作
func (n *NoopPropagator) Inject(ctx context.Context, carrier TextMapCarrier) {}

// defaultPropagator 全局默认的上下文传播器
var defaultPropagator TraceContextPropagator = &NoopPropagator{}

// SetPropagator 设置全局上下文传播器
func SetPropagator(p TraceContextPropagator) {
	defaultPropagator = p
}

// GetPropagator 获取全局上下文传播器
func GetPropagator() TraceContextPropagator {
	return defaultPropagator
}

// ExtractTraceContext 从 carrier 中提取追踪上下文
func ExtractTraceContext(ctx context.Context, carrier TextMapCarrier) context.Context {
	return defaultPropagator.Extract(ctx, carrier)
}

// InjectTraceContext 将追踪上下文注入到 carrier 中
func InjectTraceContext(ctx context.Context, carrier TextMapCarrier) {
	defaultPropagator.Inject(ctx, carrier)
}

// HTTPStatusToSpanStatusCode 将 HTTP 状态码转换为 Span 状态码
//
// 5xx 返回 SpanStatusError，4xx 返回 SpanStatusUnset，其他返回 SpanStatusOK。
func HTTPStatusToSpanStatusCode(statusCode int) SpanStatusCode {
	switch {
	case statusCode >= http.StatusInternalServerError:
		return SpanStatusError
	case statusCode >= http.StatusBadRequest:
		return SpanStatusUnset
	default:
		return SpanStatusOK
	}
}

// HTTPTraceAttributes HTTP 追踪属性集合
type HTTPTraceAttributes struct {
	Method     string // HTTP 方法
	Target     string // 请求路径
	Host       string // 主机名
	StatusCode int    // 响应状态码
	UserAgent  string // 用户代理
	ClientIP   string // 客户端 IP
}

// SetAttributes 设置所有 HTTP 相关属性到 Span
func (h *HTTPTraceAttributes) SetAttributes(span Span) {
	if h.Method != "" {
		span.SetAttribute("http.method", h.Method)
	}
	if h.Target != "" {
		span.SetAttribute("http.target", h.Target)
	}
	if h.Host != "" {
		span.SetAttribute("http.host", h.Host)
	}
	if h.StatusCode != 0 {
		span.SetAttribute("http.status_code", h.StatusCode)
		span.SetStatus(HTTPStatusToSpanStatusCode(h.StatusCode))
	}
	if h.UserAgent != "" {
		span.SetAttribute("http.user_agent", h.UserAgent)
	}
	if h.ClientIP != "" {
		span.SetAttribute("http.client_ip", h.ClientIP)
	}
}

// WithHTTPAttributes 从 HTTP 请求创建追踪属性
func WithHTTPAttributes(r *http.Request) *HTTPTraceAttributes {
	return &HTTPTraceAttributes{
		Method:    r.Method,
		Target:    r.URL.Path,
		Host:      r.Host,
		UserAgent: r.UserAgent(),
		ClientIP:  getClientIP(r),
	}
}

// WithHTTPResponseAttributes 从 HTTP 响应创建追踪属性
func WithHTTPResponseAttributes(statusCode int) *HTTPTraceAttributes {
	return &HTTPTraceAttributes{
		StatusCode: statusCode,
	}
}

// StartHTTPServerSpan 创建 HTTP 服务器端 Span
//
// 自动设置 SpanKind 为 Server，并添加 HTTP 属性。
func StartHTTPServerSpan(ctx context.Context, tracer Tracer, spanName, method, target, host string) (context.Context, Span) {
	ctx, span := tracer.Start(ctx, spanName,
		WithSpanKind(SpanKindServer),
		WithAttribute("http.method", method),
		WithAttribute("http.target", target),
		WithAttribute("http.host", host),
	)
	return ctx, span
}

// StartHTTPClientSpan 创建 HTTP 客户端 Span
//
// 自动设置 SpanKind 为 Client，并添加 HTTP 属性。
func StartHTTPClientSpan(ctx context.Context, tracer Tracer, spanName, method, target, host string) (context.Context, Span) {
	ctx, span := tracer.Start(ctx, spanName,
		WithSpanKind(SpanKindClient),
		WithAttribute("http.method", method),
		WithAttribute("http.target", target),
		WithAttribute("http.host", host),
	)
	return ctx, span
}

// HTTPTraceMiddleware HTTP 追踪中间件（标准库 http.Handler）
type HTTPTraceMiddleware struct {
	tracer Tracer
}

// NewHTTPTraceMiddleware 创建 HTTP 追踪中间件
func NewHTTPTraceMiddleware(tracer Tracer) *HTTPTraceMiddleware {
	return &HTTPTraceMiddleware{
		tracer: tracer,
	}
}

// Middleware 实现 HTTP 中间件，自动追踪请求
func (m *HTTPTraceMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 创建服务器端 Span
		ctx, span := StartHTTPServerSpan(r.Context(), m.tracer,
			r.Method+" "+r.URL.Path,
			r.Method, r.URL.Path, r.Host)
		defer span.End()

		// 包装 ResponseWriter 以捕获状态码
		wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r.WithContext(ctx))

		// 设置响应状态码属性
		respAttrs := WithHTTPResponseAttributes(wrapped.statusCode)
		respAttrs.SetAttributes(span)
	})
}

// responseWriter 包装 ResponseWriter 以捕获状态码
type responseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

// WriteHeader 捕获并设置状态码
func (rw *responseWriter) WriteHeader(code int) {
	if !rw.wroteHeader {
		rw.statusCode = code
		rw.wroteHeader = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

// getClientIP 获取客户端 IP 地址
//
// 优先从 X-Forwarded-For 和 X-Real-IP Header 获取，
// 如果都没有则从 RemoteAddr 提取。
func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			return strings.TrimSpace(parts[0])
		}
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
