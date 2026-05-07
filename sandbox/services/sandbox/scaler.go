package sandbox

import (
	"context"
	"log"
	"time"

	"github.com/mixclaw/sandbox/pkg/config"
)

// Scaler 自动扩缩容管理器，根据负载动态调整容器池大小。
//
// 职责：
//   - 监控容器池使用率
//   - 根据负载自动扩容（增加容器）
//   - 根据负载自动缩容（减少容器）
//   - 保持容器池在合理范围内
//
// 扩缩容策略：
//   - 使用率 > 80%: 扩容（增加容器）
//   - 使用率 < 20%: 缩容（减少容器）
//   - 每次调整步长为 2 个容器
//
// 并发安全：通过定期检查实现，不涉及并发状态修改。
type Scaler struct {
	cfg     *config.Config  // 全局配置
	pool    *ContainerPool  // 容器池管理器
	monitor *MonitorManager // 监控管理器
}

// NewScaler 创建自动扩缩容管理器实例。
//
// 参数说明：
//   - cfg: 全局配置，包含扩缩容参数
//   - pool: 容器池管理器
//   - monitor: 监控管理器
//
// 返回值：扩缩容管理器实例。
func NewScaler(cfg *config.Config, pool *ContainerPool, monitor *MonitorManager) *Scaler {
	return &Scaler{
		cfg:     cfg,
		pool:    pool,
		monitor: monitor,
	}
}

// Start 启动自动扩缩容服务。
//
// 参数说明：
//   - ctx: 上下文，用于控制退出
//
// 运行方式：定期检查容器池状态并执行扩缩容。
//
// 检查间隔：IdleTimeout / 10，最小为 10 秒。
//
// 使用方式：应在服务启动时在独立的 goroutine 中调用：
//
//	go scaler.Start(ctx)
func (s *Scaler) Start(ctx context.Context) {
	// 计算检查间隔
	interval := s.cfg.Pool.IdleTimeout / 10
	if interval < 10 {
		interval = 10
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	log.Println("[Scaler] Auto scaling service started")

	for {
		select {
		case <-ticker.C:
			s.checkAndScale(ctx)
		case <-ctx.Done():
			log.Println("[Scaler] Auto scaling service stopped")
			return
		}
	}
}

// checkAndScale 检查并执行扩缩容。
//
// 扩缩容逻辑：
//  1. 获取当前容器池统计信息
//  2. 计算容器使用率
//  3. 根据阈值决定扩容或缩容
//
// 扩容条件：
//   - 使用率 > 80%
//   - 总容器数 < 最大限制
//
// 缩容条件：
//   - 使用率 < 20%
//   - L1 热池容器数 > 0
func (s *Scaler) checkAndScale(ctx context.Context) {
	// Step 1: 获取统计信息
	stats := s.monitor.GetStats()
	l1Count := stats["l1_count"].(int64)
	l2Count := stats["l2_count"].(int64)
	total := l1Count + l2Count

	// Step 2: 计算使用率
	maxContainers := int64(s.cfg.Pool.MaxSize)
	utilization := float64(0)
	if maxContainers > 0 {
		utilization = float64(total) / float64(maxContainers) * 100
	}

	log.Printf("[Scaler] Check scaling: containers=%d utilization=%.1f%%", total, utilization)

	// Step 3: 扩缩容阈值
	scaleUpThreshold := float64(80)
	scaleDownThreshold := float64(20)
	scaleStep := int64(2)

	// Step 4: 执行扩容
	if utilization > scaleUpThreshold && total < maxContainers {
		count := int(maxContainers - total)
		if count > int(scaleStep) {
			count = int(scaleStep)
		}
		log.Printf("[Scaler] Scale up triggered: adding %d containers", count)
		s.pool.ScaleUp(ctx, count)
	} else if utilization < scaleDownThreshold && l1Count > 0 {
		// Step 5: 执行缩容
		count := int(l1Count / 2)
		if count > int(scaleStep) {
			count = int(scaleStep)
		}
		if count > 0 {
			log.Printf("[Scaler] Scale down triggered: removing %d containers", count)
			s.pool.ScaleDown(ctx, count)
		}
	}
}
