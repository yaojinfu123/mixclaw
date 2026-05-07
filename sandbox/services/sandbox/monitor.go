package sandbox

import (
	"log"
	"sync/atomic"
	"time"

	"github.com/mixclaw/sandbox/pkg/config"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// MonitorManager 监控管理器，负责收集和暴露系统运行指标。
//
// 职责：
//   - 记录请求 QPS（每秒查询数）
//   - 记录代码执行次数和耗时
//   - 追踪容器池状态（L1/L2/L3）
//   - 提供 Prometheus 指标接口
//
// 并发安全：使用 atomic 类型进行计数，可安全并发更新。
// Prometheus 指标本身也是并发安全的。
type MonitorManager struct {
	cfg *config.Config // 全局配置

	// 原子计数器（用于快速统计）
	qpsCounter       atomic.Int64 // QPS 计数器
	executionCounter atomic.Int64 // 执行次数计数器
	l1Count          atomic.Int64 // L1 热池容器数
	l2Count          atomic.Int64 // L2 池容器数
	l3QueueLength    atomic.Int64 // L3 队列长度

	// Prometheus 指标（用于外部监控系统）
	qpsMetric       prometheus.Counter // QPS 累计计数
	executionMetric prometheus.Counter // 执行次数累计计数
	l1Metric        prometheus.Gauge   // L1 池大小
	l2Metric        prometheus.Gauge   // L2 池大小
	l3Metric        prometheus.Gauge   // L3 队列长度
}

// NewMonitorManager 创建监控管理器实例。
//
// 参数说明：
//   - cfg: 全局配置，包含监控开关等参数
//
// 返回值：监控管理器实例。
//
// 初始化流程：
//  1. 保存配置引用
//  2. 如果监控启用，初始化 Prometheus 指标
func NewMonitorManager(cfg *config.Config) *MonitorManager {
	mm := &MonitorManager{
		cfg: cfg,
	}

	if cfg.Monitor.Enabled {
		mm.initMetrics()
	}

	return mm
}

// initMetrics 初始化 Prometheus 指标。
//
// 注册的指标：
//   - sandbox_requests_total: 总请求数
//   - sandbox_executions_total: 总执行次数
//   - sandbox_l1_pool_size: L1 热池大小
//   - sandbox_l2_pool_size: L2 池大小
//   - sandbox_l3_queue_length: L3 队列长度
//
// 访问方式：通过 /metrics 端点访问（由 router.go 配置）。
func (mm *MonitorManager) initMetrics() {
	mm.qpsMetric = promauto.NewCounter(prometheus.CounterOpts{
		Name: "sandbox_requests_total",
		Help: "Total number of requests",
	})

	mm.executionMetric = promauto.NewCounter(prometheus.CounterOpts{
		Name: "sandbox_executions_total",
		Help: "Total number of code executions",
	})

	mm.l1Metric = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "sandbox_l1_pool_size",
		Help: "Number of containers in L1 hot pool",
	})

	mm.l2Metric = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "sandbox_l2_pool_size",
		Help: "Number of containers in L2 pool",
	})

	mm.l3Metric = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "sandbox_l3_queue_length",
		Help: "Length of L3 waiting queue",
	})

	log.Println("[MonitorManager] Prometheus 指标初始化完成")
}

// RecordQPS 记录一次请求。
//
// 用途：在处理每个请求时调用，用于统计 QPS。
//
// 并发安全：使用原子操作，可安全并发调用。
func (mm *MonitorManager) RecordQPS() {
	mm.qpsCounter.Add(1)
	if mm.cfg.Monitor.Enabled {
		mm.qpsMetric.Inc()
	}
}

// RecordExecution 记录一次代码执行。
//
// 参数说明：
//   - duration: 执行耗时
//
// 用途：在代码执行完成后调用，用于统计执行次数和性能。
//
// 并发安全：使用原子操作，可安全并发调用。
func (mm *MonitorManager) RecordExecution(duration time.Duration) {
	mm.executionCounter.Add(1)
	if mm.cfg.Monitor.Enabled {
		mm.executionMetric.Inc()
	}
}

// UpdateL1Count 更新 L1 热池容器数量。
//
// 参数说明：
//   - count: 当前 L1 池中的容器数量
//
// 调用时机：容器池状态变化时（创建、销毁、获取、释放）。
//
// 并发安全：使用原子操作，可安全并发调用。
func (mm *MonitorManager) UpdateL1Count(count int64) {
	mm.l1Count.Store(count)
	if mm.cfg.Monitor.Enabled {
		mm.l1Metric.Set(float64(count))
	}
}

// UpdateL2Count 更新 L2 池容器数量。
//
// 参数说明：
//   - count: 当前 L2 池中的容器数量
//
// 调用时机：L2 池状态变化时（按需创建、销毁）。
//
// 并发安全：使用原子操作，可安全并发调用。
func (mm *MonitorManager) UpdateL2Count(count int64) {
	mm.l2Count.Store(count)
	if mm.cfg.Monitor.Enabled {
		mm.l2Metric.Set(float64(count))
	}
}

// UpdateL3QueueLength 更新 L3 等待队列长度。
//
// 参数说明：
//   - length: 当前队列中的等待请求数
//
// 调用时机：请求进入或离开 L3 队列时。
//
// 并发安全：使用原子操作，可安全并发调用。
func (mm *MonitorManager) UpdateL3QueueLength(length int64) {
	mm.l3QueueLength.Store(length)
	if mm.cfg.Monitor.Enabled {
		mm.l3Metric.Set(float64(length))
	}
}

// RecordAcquire 记录获取容器的耗时。
//
// 参数说明：
//   - poolLevel: 池级别（"L1", "L2", "L3"）
//   - duration: 获取耗时
//
// 用途：用于性能分析和优化，识别瓶颈。
//
// 注意：当前实现仅记录日志，未来可扩展为 Prometheus Histogram。
func (mm *MonitorManager) RecordAcquire(poolLevel string, duration time.Duration) {
	log.Printf("[Monitor] 获取容器耗时: pool=%s duration=%v", poolLevel, duration)
}

// GetStats 获取当前统计信息。
//
// 返回值：包含各项指标的字典。
//
// 用途：供健康检查或管理接口使用，快速查看系统状态。
//
// 返回指标：
//   - qps: 总请求数
//   - executions: 总执行次数
//   - l1_count: L1 池大小
//   - l2_count: L2 池大小
//   - l3_queue: L3 队列长度
func (mm *MonitorManager) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"qps":        mm.qpsCounter.Load(),
		"executions": mm.executionCounter.Load(),
		"l1_count":   mm.l1Count.Load(),
		"l2_count":   mm.l2Count.Load(),
		"l3_queue":   mm.l3QueueLength.Load(),
	}
}
