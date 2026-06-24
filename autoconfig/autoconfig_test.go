package autoconfig

import (
	"testing"

	tracingcore "github.com/xudefa/go-boot-tracing/core"

	"github.com/xudefa/go-boot/boot"
	"github.com/xudefa/go-boot/constants"
	bootcontext "github.com/xudefa/go-boot/context"
	bootcore "github.com/xudefa/go-boot/core"
	"github.com/xudefa/go-boot/environment"
	"github.com/xudefa/go-boot/event"
)

// TestTracingAutoConfiguration_NoopTracerProvider 测试无端点配置时使用 NoopTracerProvider
func TestTracingAutoConfiguration_NoopTracerProvider(t *testing.T) {
	propSource := environment.NewMapPropertySource(
		"test",
		environment.PriorityHigh,
		map[string]any{
			constants.TracingEnabled:     constants.ConditionTrue,
			constants.TracingServiceName: "test-service",
		},
	)

	app, err := boot.NewApplication(
		boot.WithAppName("test-tracing"),
		boot.WithPropertySource(propSource),
	)
	if err != nil {
		t.Fatalf("Failed to create application: %v", err)
	}
	defer app.Stop()

	// 创建适配 boot.ApplicationContext 的上下文
	ctx := &testAppContext{appCtx: app.Context()}
	cfg := &TracingAutoConfiguration{}
	if err := cfg.Configure(ctx); err != nil {
		t.Fatalf("Configure() error = %v", err)
	}

	// 验证 TracerProvider 已注册
	provider, err := ctx.Get(tracerProviderBeanID)
	if err != nil {
		t.Fatalf("Failed to get TracerProvider bean: %v", err)
	}
	if _, ok := provider.(*tracingcore.NoopTracerProvider); !ok {
		t.Errorf("Expected NoopTracerProvider, got %T", provider)
	}

	// 验证 Tracer 已注册
	tracer, err := ctx.Get(tracerBeanID)
	if err != nil {
		t.Fatalf("Failed to get Tracer bean: %v", err)
	}
	if tracer == nil {
		t.Error("Tracer should not be nil")
	}
}

// testAppContext 适配 DefaultApplicationContext 到 boot.ApplicationContext
type testAppContext struct {
	appCtx *bootcontext.DefaultApplicationContext
}

func (a *testAppContext) Container() bootcore.Container {
	return a.appCtx.Container()
}

func (a *testAppContext) Environment() *environment.Environment {
	return a.appCtx.Environment()
}

func (a *testAppContext) Register(name string, opts ...bootcore.BuilderOption) error {
	return a.appCtx.Register(name, opts...)
}

func (a *testAppContext) Get(name string) (any, error) {
	return a.appCtx.Get(name)
}

func (a *testAppContext) EventBus() interface {
	Publish(event.ApplicationEvent)
} {
	return a.appCtx.EventBus()
}
