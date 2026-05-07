package sandbox

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/mixclaw/sandbox/pkg/config"
	"github.com/mixclaw/sandbox/pkg/model"
)

// ContainerPool 容器池管理器，实现三级缓存策略以优化容器获取性能。
//
// 三级缓存架构：
//   - L1 Hot Pool: 预热的空闲容器池，获取速度最快（毫秒级）
//   - L2 On-Demand: 按需创建容器池，需要等待容器启动（秒级）
//   - L3 Queue: 等待队列，当池满时排队等待可用容器
//
// 并发安全：使用 sync.RWMutex 保护内部状态，支持并发读写。
// 读操作使用 RLock，写操作使用 Lock。
type ContainerPool struct {
	mu        sync.RWMutex      // 读写锁，保护并发访问
	cfg       *config.Config    // 全局配置
	container *ContainerManager // 容器管理器
	template  *TemplateManager  // 语言模板管理器
	session   *SessionManager   // 会话管理器
	monitor   *MonitorManager   // 监控管理器

	l1HotPool map[string]*model.ContainerInstance // L1 热池：预热的空闲容器
	l2Pool    map[string]*model.ContainerInstance // L2 池：按需创建的容器
	l3Queue   chan *QueueItem                     // L3 队列：等待获取的请求

	sandboxes map[string]*model.ContainerInstance // 所有沙箱的索引（按 sandboxID）

	totalCreated   atomic.Int64 // 累计创建容器数（用于监控）
	totalDestroyed atomic.Int64 // 累计销毁容器数（用于监控）
}

// QueueItem L3 队列中的等待项。
//
// 用途：当 L1 和 L2 都无法提供容器时，请求进入 L3 队列等待。
// 当有容器释放时，会通过 Result 或 Error 通道通知等待者。
type QueueItem struct {
	Language  string                        // 请求的语言类型
	SessionID string                        // 关联的会话 ID
	Result    chan *model.ContainerInstance // 成功时返回容器实例
	Error     chan error                    // 失败时返回错误
}

// NewContainerPool 创建容器池实例。
//
// 参数说明：
//   - cfg: 全局配置，包含池大小、超时等参数
//   - cm: 容器管理器，用于创建和销毁容器
//   - tm: 语言模板管理器，用于获取语言配置
//   - sm: 会话管理器，用于关联会话
//   - mm: 监控管理器，用于记录指标
//
// 返回值：容器池实例。
//
// 注意：创建后需要调用 Preheat() 方法预热容器。
func NewContainerPool(cfg *config.Config, cm *ContainerManager, tm *TemplateManager, sm *SessionManager, mm *MonitorManager) *ContainerPool {
	pool := &ContainerPool{
		cfg:       cfg,
		container: cm,
		template:  tm,
		session:   sm,
		monitor:   mm,
		l1HotPool: make(map[string]*model.ContainerInstance),
		l2Pool:    make(map[string]*model.ContainerInstance),
		sandboxes: make(map[string]*model.ContainerInstance),
		l3Queue:   make(chan *QueueItem, 100),
	}
	return pool
}

// Preheat 预热 L1 热池，创建指定数量的空闲容器。
//
// 参数说明：
//   - ctx: 上下文，用于控制超时和取消
//
// 返回值：
//   - error: 预热过程中的错误（部分失败不影响整体）
//
// 预热流程：
//  1. 读取配置中的 InitialSize（初始容器数）
//  2. 循环创建容器并加入 L1 热池
//  3. 更新监控指标
//
// 使用场景：服务启动时调用，提前准备好容器以减少首次请求延迟。
//
// 并发安全：此方法应仅在初始化时调用，不建议并发调用。
func (p *ContainerPool) Preheat(ctx context.Context) error {
	count := p.cfg.Pool.InitialSize
	if count <= 0 {
		return nil
	}

	log.Printf("[Pool] Preheating L1 hot pool, count: %d", count)

	// 循环创建容器
	for i := 0; i < count; i++ {
		inst := p.newContainerInstance("python", model.PoolLevelL1)
		if err := p.container.CreateContainer(ctx, inst); err != nil {
			log.Printf("[Pool] Failed to create container during preheat: %v", err)
			continue
		}
		p.l1HotPool[inst.SandboxID] = inst
		p.sandboxes[inst.SandboxID] = inst
		p.totalCreated.Add(1)
	}

	hotCount := len(p.l1HotPool)
	log.Printf("[Pool] L1 hot pool preheat complete, available: %d", hotCount)

	// 更新监控指标
	if p.monitor != nil {
		p.monitor.UpdateL1Count(int64(hotCount))
	}

	return nil
}

// Acquire 从容器池获取一个可用的容器实例。
//
// 参数说明：
//   - ctx: 上下文，用于控制超时和取消
//   - language: 期望的编程语言类型（如 "python", "javascript"）
//   - sessionID: 关联的会话 ID，用于追踪和隔离
//
// 返回值：
//   - *model.ContainerInstance: 获取到的容器实例
//   - error: 获取失败时返回错误
//
// 获取策略（按优先级）：
//  1. L1 热池：优先匹配语言类型，其次取任意可用容器
//  2. L2 按需创建：创建新容器（受 MaxSize 限制）
//  3. L3 队列：排队等待可用容器（受 AcquireTimeout 限制）
//
// 性能指标：
//   - L1 命中：毫秒级
//   - L2 创建：秒级（取决于容器启动速度）
//   - L3 等待：取决于队列长度和容器释放速度
//
// 并发安全：此方法使用读写锁保护内部状态，可安全并发调用。
func (p *ContainerPool) Acquire(ctx context.Context, language string, sessionID string) (*model.ContainerInstance, error) {
	startTime := time.Now()

	// Step 1: 尝试从 L1 热池获取
	if inst := p.acquireFromL1(language); inst != nil {
		elapsed := time.Since(startTime)
		log.Printf("[Pool] L1 hit: sandbox=%s lang=%s elapsed=%v", inst.SandboxID[:8], language, elapsed)
		if p.monitor != nil {
			p.monitor.RecordAcquire("L1", elapsed)
		}
		return inst, nil
	}

	// Step 2: 尝试从 L2 按需创建
	if inst, err := p.acquireFromL2(ctx, language, sessionID); err == nil {
		elapsed := time.Since(startTime)
		log.Printf("[Pool] L2 create: sandbox=%s lang=%s elapsed=%v", inst.SandboxID[:8], language, elapsed)
		if p.monitor != nil {
			p.monitor.RecordAcquire("L2", elapsed)
		}
		return inst, nil
	}

	// Step 3: 进入 L3 队列等待
	inst, err := p.acquireFromL3(ctx, language, sessionID)
	if err != nil {
		if p.monitor != nil {
			p.monitor.RecordAcquire("L3", time.Since(startTime))
		}
		return nil, err
	}

	elapsed := time.Since(startTime)
	log.Printf("[Pool] L3 queue acquire: sandbox=%s lang=%s elapsed=%v", inst.SandboxID[:8], language, elapsed)
	if p.monitor != nil {
		p.monitor.RecordAcquire("L3", elapsed)
	}
	return inst, nil
}

// acquireFromL1 从 L1 热池获取容器。
//
// 参数说明：
//   - language: 期望的编程语言类型
//
// 返回值：
//   - *model.ContainerInstance: 获取到的容器实例，nil 表示 L1 无可用容器
//
// 获取策略：
//  1. 优先匹配语言类型
//  2. 其次取任意可用容器（支持跨语言复用）
//
// 并发安全：此方法使用写锁，因为会修改 L1 热池。
func (p *ContainerPool) acquireFromL1(language string) *model.ContainerInstance {
	p.mu.Lock()
	defer p.mu.Unlock()

	// 优先匹配语言类型
	for id, inst := range p.l1HotPool {
		if inst.Language == language && inst.IsAvailable() {
			delete(p.l1HotPool, id)
			inst.SetState(model.ContainerStateRunning)
			return inst
		}
	}

	// 其次取任意可用容器
	for id, inst := range p.l1HotPool {
		if inst.IsAvailable() {
			delete(p.l1HotPool, id)
			inst.SetState(model.ContainerStateRunning)
			return inst
		}
	}

	return nil
}

// acquireFromL2 按需创建容器（L2 策略）。
//
// 参数说明：
//   - ctx: 上下文
//   - language: 编程语言类型
//   - sessionID: 会话 ID
//
// 返回值：
//   - *model.ContainerInstance: 新创建的容器实例
//   - error: 创建失败时返回错误
//
// 限制条件：
//   - 受 MaxSize 限制，超过上限返回错误
//   - 创建过程需要等待容器启动
//
// 并发安全：此方法使用写锁保护池状态。
func (p *ContainerPool) acquireFromL2(ctx context.Context, language string, sessionID string) (*model.ContainerInstance, error) {
	p.mu.Lock()

	// 检查池是否已满
	if len(p.l2Pool)+len(p.l1HotPool) >= p.cfg.Pool.MaxSize {
		p.mu.Unlock()
		return nil, fmt.Errorf("container pool is full")
	}

	inst := p.newContainerInstance(language, model.PoolLevelL2)
	p.mu.Unlock()

	// 创建容器（耗时操作，在锁外执行）
	if err := p.container.CreateContainer(ctx, inst); err != nil {
		return nil, fmt.Errorf("failed to create container: %w", err)
	}

	// 加入池中
	p.mu.Lock()
	p.l2Pool[inst.SandboxID] = inst
	p.sandboxes[inst.SandboxID] = inst
	p.totalCreated.Add(1)
	p.mu.Unlock()

	if p.monitor != nil {
		p.monitor.UpdateL2Count(int64(len(p.l2Pool)))
	}

	return inst, nil
}

// acquireFromL3 进入 L3 队列等待可用容器。
//
// 参数说明：
//   - ctx: 上下文
//   - language: 编程语言类型
//   - sessionID: 会话 ID
//
// 返回值：
//   - *model.ContainerInstance: 获取到的容器实例
//   - error: 等待超时或队列满时返回错误
//
// 等待策略：
//   - 队列满：立即返回错误
//   - 等待超时：由 AcquireTimeout 配置控制
//   - 有容器释放：通过 ProcessL3Queue 处理
//
// 并发安全：此方法使用通道进行同步，可安全并发调用。
func (p *ContainerPool) acquireFromL3(ctx context.Context, language string, sessionID string) (*model.ContainerInstance, error) {
	// 创建等待项
	item := &QueueItem{
		Language:  language,
		SessionID: sessionID,
		Result:    make(chan *model.ContainerInstance, 1),
		Error:     make(chan error, 1),
	}

	// 尝试加入队列
	select {
	case p.l3Queue <- item:
	default:
		return nil, fmt.Errorf("queue is full, please try again later")
	}

	if p.monitor != nil {
		p.monitor.UpdateL3QueueLength(int64(len(p.l3Queue)))
	}

	// 等待结果或超时
	timeout := time.Duration(p.cfg.Pool.AcquireTimeout) * time.Second
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case inst := <-item.Result:
		if p.monitor != nil {
			p.monitor.UpdateL3QueueLength(int64(len(p.l3Queue)))
		}
		return inst, nil
	case err := <-item.Error:
		if p.monitor != nil {
			p.monitor.UpdateL3QueueLength(int64(len(p.l3Queue)))
		}
		return nil, err
	case <-timer.C:
		if p.monitor != nil {
			p.monitor.UpdateL3QueueLength(int64(len(p.l3Queue)))
		}
		return nil, fmt.Errorf("wait timeout")
	}
}

// Release 将容器释放回池中，供后续请求复用。
//
// 参数说明：
//   - inst: 要释放的容器实例
//
// 释放策略：
//   - 已销毁的容器不处理
//   - L1 级别的容器放回 L1 热池
//   - L2 级别的容器不放回（当前实现）
//
// 注意：释放前应确保容器状态正常，无残留进程或文件。
//
// 并发安全：此方法使用写锁保护池状态。
func (p *ContainerPool) Release(inst *model.ContainerInstance) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// 已销毁的容器不处理
	if inst.GetState() == model.ContainerStateDestroyed {
		return
	}

	// 更新状态
	inst.SetState(model.ContainerStateIdle)
	inst.LastActiveAt = time.Now()

	// L1 级别的容器放回热池
	if inst.PoolLevel == model.PoolLevelL1 {
		p.l1HotPool[inst.SandboxID] = inst
		if p.monitor != nil {
			p.monitor.UpdateL1Count(int64(len(p.l1HotPool)))
		}
	}
}

// GetSandbox 根据 sandboxID 获取容器实例。
//
// 参数说明：
//   - sandboxID: 沙箱唯一标识
//
// 返回值：
//   - *model.ContainerInstance: 容器实例
//   - bool: 是否存在
//
// 并发安全：此方法使用读锁，允许并发读取。
func (p *ContainerPool) GetSandbox(sandboxID string) (*model.ContainerInstance, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	inst, ok := p.sandboxes[sandboxID]
	return inst, ok
}

// ListSandboxes 列出所有沙箱，支持按状态和语言过滤。
//
// 参数说明：
//   - filterState: 状态过滤条件，空字符串表示不过滤
//   - language: 语言过滤条件，空字符串表示不过滤
//
// 返回值：符合条件的容器实例列表。
//
// 并发安全：此方法使用读锁，允许并发读取。
func (p *ContainerPool) ListSandboxes(filterState model.ContainerState, language string) []*model.ContainerInstance {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var result []*model.ContainerInstance
	for _, inst := range p.sandboxes {
		// 状态过滤
		if filterState != "" && inst.GetState() != filterState {
			continue
		}
		// 语言过滤
		if language != "" && inst.Language != language {
			continue
		}
		result = append(result, inst)
	}
	return result
}

// Destroy 销毁指定的沙箱容器。
//
// 参数说明：
//   - ctx: 上下文
//   - sandboxID: 要销毁的沙箱 ID
//
// 返回值：
//   - error: 销毁失败时返回错误
//
// 销毁流程：
//  1. 从所有池中移除记录
//  2. 调用 ContainerManager 销毁容器
//  3. 更新统计数据
//
// 注意：此操作不可逆，容器数据将永久丢失。
//
// 并发安全：此方法使用写锁保护池状态。
func (p *ContainerPool) Destroy(ctx context.Context, sandboxID string) error {
	p.mu.Lock()
	inst, ok := p.sandboxes[sandboxID]
	if !ok {
		p.mu.Unlock()
		return fmt.Errorf("sandbox not found")
	}

	// 从所有池中移除
	delete(p.sandboxes, sandboxID)
	delete(p.l1HotPool, sandboxID)
	delete(p.l2Pool, sandboxID)
	p.mu.Unlock()

	// 销毁容器
	if err := p.container.DestroyContainer(ctx, inst); err != nil {
		return fmt.Errorf("failed to destroy container: %w", err)
	}

	p.totalDestroyed.Add(1)
	return nil
}

// ProcessL3Queue 处理 L3 队列中的等待请求。
//
// 参数说明：
//   - ctx: 上下文，用于控制退出
//
// 处理逻辑：
//   - 从 L3 队列取出等待项
//   - 尝试从 L1 热池获取可用容器
//   - 通过通道通知等待者
//
// 使用方式：应在独立的 goroutine 中运行此方法。
//
// 并发安全：此方法会修改 L1 热池，使用写锁保护。
func (p *ContainerPool) ProcessL3Queue(ctx context.Context) {
	for {
		select {
		case item := <-p.l3Queue:
			// 尝试从 L1 热池获取容器
			for id, inst := range p.l1HotPool {
				if inst.IsAvailable() {
					p.mu.Lock()
					delete(p.l1HotPool, id)
					p.mu.Unlock()
					inst.SetState(model.ContainerStateRunning)
					item.Result <- inst
					continue
				}
			}
			// 无可用容器
			item.Error <- fmt.Errorf("no available container")
		case <-ctx.Done():
			return
		}
	}
}

// ScaleUp 扩容 L1 热池，创建更多空闲容器。
//
// 参数说明：
//   - ctx: 上下文
//   - count: 要创建的容器数量
//
// 返回值：
//   - error: 扩容过程中的错误
//
// 限制条件：
//   - 受 MaxSize 限制，不会超过上限
//   - 创建失败会记录日志但不会中断整体流程
//
// 并发安全：此方法使用写锁保护池状态。
func (p *ContainerPool) ScaleUp(ctx context.Context, count int) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i := 0; i < count; i++ {
		// 检查是否达到上限
		if len(p.l1HotPool)+len(p.l2Pool) >= p.cfg.Pool.MaxSize {
			break
		}

		inst := p.newContainerInstance("python", model.PoolLevelL1)

		// 创建容器（在锁外执行耗时操作）
		p.mu.Unlock()
		err := p.container.CreateContainer(ctx, inst)
		p.mu.Lock()

		if err != nil {
			log.Printf("[Pool] Failed to create container during scale up: %v", err)
			continue
		}

		p.l1HotPool[inst.SandboxID] = inst
		p.sandboxes[inst.SandboxID] = inst
		p.totalCreated.Add(1)
		log.Printf("[Pool] Scale up success: sandbox=%s", inst.SandboxID[:8])
	}

	if p.monitor != nil {
		p.monitor.UpdateL1Count(int64(len(p.l1HotPool)))
	}

	return nil
}

// ScaleDown 缩容 L1 热池，销毁空闲容器。
//
// 参数说明：
//   - ctx: 上下文
//   - count: 要销毁的容器数量
//
// 返回值：
//   - error: 缩容过程中的错误
//
// 销毁策略：
//   - 只销毁空闲（Available）状态的容器
//   - 异步执行销毁操作，不阻塞主流程
//
// 并发安全：此方法使用写锁保护池状态。
func (p *ContainerPool) ScaleDown(ctx context.Context, count int) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	destroyed := 0
	for id, inst := range p.l1HotPool {
		if destroyed >= count {
			break
		}
		// 只销毁空闲容器
		if !inst.IsAvailable() {
			continue
		}

		// 从池中移除
		delete(p.l1HotPool, id)
		delete(p.sandboxes, id)

		// 异步销毁
		go func(sandboxID string, containerInst *model.ContainerInstance) {
			p.container.DestroyContainer(ctx, containerInst)
			p.totalDestroyed.Add(1)
		}(id, inst)

		destroyed++
		log.Printf("[Pool] Scale down destroy: sandbox=%s", id[:8])
	}

	if p.monitor != nil {
		p.monitor.UpdateL1Count(int64(len(p.l1HotPool)))
	}

	return nil
}

// newContainerInstance 创建新的容器实例模型。
//
// 参数说明：
//   - language: 编程语言类型
//   - level: 池级别（L1/L2/L3）
//
// 返回值：初始化后的容器实例模型。
//
// 注意：此方法仅创建模型，不创建实际的 Docker 容器。
func (p *ContainerPool) newContainerInstance(language string, level model.PoolLevel) *model.ContainerInstance {
	return &model.ContainerInstance{
		ID:           uuid.New().String(),
		SandboxID:    uuid.New().String(),
		State:        model.ContainerStateCreating,
		PoolLevel:    level,
		Language:     language,
		Image:        p.template.getImage(language),
		EnvVars:      make(map[string]string),
		Metadata:     make(map[string]string),
		CreatedAt:    time.Now(),
		LastActiveAt: time.Now(),
	}
}

// Close 关闭容器池，销毁所有容器。
//
// 参数说明：
//   - ctx: 上下文
//
// 用途：在服务关闭时调用，释放所有资源。
//
// 注意：此操作会销毁所有容器，包括正在使用的容器。
func (p *ContainerPool) Close(ctx context.Context) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, inst := range p.sandboxes {
		_ = p.container.DestroyContainer(ctx, inst)
	}
}
