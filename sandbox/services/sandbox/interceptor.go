package sandbox

import (
	"context"
	"log"
	"runtime/debug"
	"time"

	"github.com/mixclaw/sandbox/pkg/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RateLimitInterceptor 限流拦截器，基于令牌桶算法实现。
//
// 职责：
//   - 限制并发请求数量
//   - 防止系统过载
//   - 记录请求 QPS
//
// 实现方式：使用带缓冲的 channel 作为令牌桶。
// 令牌数由配置中的 RateLimitBurst 控制。
//
// 并发安全：channel 操作本身是并发安全的。
type RateLimitInterceptor struct {
	cfg     *config.Config  // 全局配置
	monitor *MonitorManager // 监控管理器
	tokens  chan struct{}   // 令牌桶（缓冲 channel）
}

// NewRateLimitInterceptor 创建限流拦截器实例。
//
// 参数说明：
//   - cfg: 全局配置，包含限流参数
//   - monitor: 监控管理器，用于记录 QPS
//
// 返回值：限流拦截器实例。
func NewRateLimitInterceptor(cfg *config.Config, monitor *MonitorManager) *RateLimitInterceptor {
	return &RateLimitInterceptor{
		cfg:     cfg,
		monitor: monitor,
		tokens:  make(chan struct{}, cfg.Security.RateLimitBurst),
	}
}

// UnaryInterceptor 一元拦截器，用于 gRPC 请求的限流和监控。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 请求对象
//   - info: RPC 调用信息
//   - handler: 实际的处理函数
//
// 返回值：
//   - interface{}: 响应对象
//   - error: 错误信息
//
// 功能：
//   - 限流：超过限制返回 ResourceExhausted 错误
//   - 监控：记录 QPS 和延迟
//   - 日志：记录 RPC 调用信息
func (r *RateLimitInterceptor) UnaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// Step 1: 尝试获取令牌
	select {
	case r.tokens <- struct{}{}:
		defer func() { <-r.tokens }()
	default:
		return nil, status.Errorf(codes.ResourceExhausted, "请求过于频繁，请稍后重试")
	}

	// Step 2: 记录 QPS
	if r.monitor != nil {
		r.monitor.RecordQPS()
	}

	// Step 3: 执行请求并记录延迟
	start := time.Now()
	resp, err := handler(ctx, req)
	latency := time.Since(start)

	log.Printf("[Interceptor] RPC: %s Latency: %v", info.FullMethod, latency)

	return resp, err
}

// RecoveryInterceptor 恢复拦截器，用于捕获 panic 并防止服务崩溃。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 请求对象
//   - info: RPC 调用信息
//   - handler: 实际的处理函数
//
// 返回值：
//   - interface{}: 响应对象
//   - error: 错误信息
//
// 功能：
//   - 捕获 panic
//   - 记录错误日志和堆栈信息
//   - 防止服务崩溃
//
// 使用方式：应作为第一个拦截器注册，确保其他拦截器也能被恢复。
func RecoveryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[Recovery] panic recovered: %v\n%s", r, debug.Stack())
		}
	}()

	return handler(ctx, req)
}

// LoggingInterceptor 日志拦截器，用于记录请求和响应信息。
//
// 参数说明：
//   - ctx: 上下文
//   - req: 请求对象
//   - info: RPC 调用信息
//   - handler: 实际的处理函数
//
// 返回值：
//   - interface{}: 响应对象
//   - error: 错误信息
//
// 功能：
//   - 记录请求开始
//   - 记录请求失败
//
// 用途：用于调试和审计。
func LoggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	log.Printf("[Logging] 收到请求: %s", info.FullMethod)
	resp, err := handler(ctx, req)
	if err != nil {
		log.Printf("[Logging] 请求失败: %s error: %v", info.FullMethod, err)
	}
	return resp, err
}
