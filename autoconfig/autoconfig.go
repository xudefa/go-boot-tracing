// Package autoconfig 提供了 go-boot-tracing 的自动配置
//
// 通过 go-boot 的条件装配机制，自动注册追踪组件。
//
// # 配置项
//
//   - tracing.enabled: 是否启用追踪（true/false）
//   - tracing.service-name: 服务名称
//   - tracing.service-version: 服务版本
//   - tracing.environment: 环境名称（dev/staging/prod）
//   - tracing.exporter.endpoint: OTLP 导出端点
//   - tracing.exporter.insecure: 是否使用不安全连接
//   - tracing.sampling: 采样率（0.0-1.0）
//
// # 使用示例
//
// 在 application.yaml 中配置：
//
//	tracing:
//	  enabled: true
//	  service-name: my-service
//	  exporter:
//	    endpoint: localhost:4318
//	    insecure: true
//	  sampling: 1.0
package autoconfig

import (
	"github.com/xudefa/go-boot-tracing/core"
	"github.com/xudefa/go-boot-tracing/opentelemetry"

	"github.com/xudefa/go-boot/boot"
	"github.com/xudefa/go-boot/condition"
	"github.com/xudefa/go-boot/constants"
	bootcore "github.com/xudefa/go-boot/core"
	"github.com/xudefa/go-boot/environment"
)

const (
	// tracerProviderBeanID TracerProvider Bean ID
	tracerProviderBeanID = constants.TracerProviderBeanID
	// tracerBeanID Tracer Bean ID
	tracerBeanID = constants.TracerBeanID
)

func init() {
	// 注册自动配置，当 tracing.enabled=true 时生效
	boot.RegisterAutoConfig(
		&TracingAutoConfiguration{},
		condition.OnProperty(constants.TracingEnabled, constants.ConditionTrue),
	)
}

// TracingAutoConfiguration 追踪自动配置
type TracingAutoConfiguration struct{}

// Configure 执行自动配置逻辑，注册追踪器到 IoC 容器
//
// 如果配置了 OpenTelemetry 端点，则使用 OpenTelemetry 实现，
// 否则使用 NoopTracerProvider 作为默认实现。
func (c *TracingAutoConfiguration) Configure(ctx boot.ApplicationContext) error {
	env := ctx.Environment()

	// 检查是否配置了 OpenTelemetry 端点
	endpoint := env.GetString(constants.TracingExporterEndpoint, "")
	if endpoint != "" {
		return c.configureOpenTelemetry(ctx, env)
	}

	// 默认使用 NoopTracerProvider
	provider := &core.NoopTracerProvider{}
	if err := ctx.Register(tracerProviderBeanID,
		bootcore.Bean(provider),
		bootcore.Singleton()); err != nil {
		return err
	}

	tracer := provider.Tracer(env.GetString(constants.TracingServiceName, "go-boot-app"))
	if err := ctx.Register(tracerBeanID,
		bootcore.Bean(tracer),
		bootcore.Singleton()); err != nil {
		return err
	}

	return nil
}

// configureOpenTelemetry 配置 OpenTelemetry 追踪
func (c *TracingAutoConfiguration) configureOpenTelemetry(ctx boot.ApplicationContext, env *environment.Environment) error {
	cfg := opentelemetry.Config{
		ServiceName:    env.GetString(constants.TracingServiceName, "go-boot-app"),
		ServiceVersion: env.GetString(constants.TracingServiceVersion, ""),
		Environment:    env.GetString(constants.TracingEnvironment, ""),
		Endpoint:       env.GetString(constants.TracingExporterEndpoint, "localhost:4318"),
		Insecure:       env.GetBool(constants.TracingExporterInsecure, true),
		SamplingRatio:  env.GetFloat64(constants.TracingSampling, 1.0),
	}

	provider, err := opentelemetry.NewTracerProvider(cfg)
	if err != nil {
		return err
	}

	if err := ctx.Register(tracerProviderBeanID,
		bootcore.Bean(provider),
		bootcore.Singleton()); err != nil {
		return err
	}

	tracer := provider.Tracer(cfg.ServiceName)
	if err := ctx.Register(tracerBeanID,
		bootcore.Bean(tracer),
		bootcore.Singleton()); err != nil {
		return err
	}

	// 设置全局 TracerProvider
	core.SetTracerProvider(provider)

	// 设置 OpenTelemetry 传播器
	core.SetPropagator(&opentelemetry.OTelPropagator{})

	return nil
}
