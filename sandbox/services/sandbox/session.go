package sandbox

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/mixclaw/sandbox/pkg/config"
	"github.com/mixclaw/sandbox/pkg/model"
)

// SessionManager 会话管理器，负责用户会话的创建、查询、更新和清理。
//
// 职责：
//   - 创建和管理用户会话
//   - 维护会话与沙箱的关联关系
//   - 存储会话级别的变量
//   - 定期清理过期会话
//
// 并发安全：使用 sync.RWMutex 保护内部状态，支持并发读写。
type SessionManager struct {
	mu       sync.RWMutex              // 读写锁，保护并发访问
	cfg      *config.Config            // 全局配置
	sessions map[string]*model.Session // 会话存储（按 sessionID 索引）
}

// NewSessionManager 创建会话管理器实例。
//
// 参数说明：
//   - cfg: 全局配置，包含会话超时等参数
//
// 返回值：会话管理器实例。
func NewSessionManager(cfg *config.Config) *SessionManager {
	return &SessionManager{
		cfg:      cfg,
		sessions: make(map[string]*model.Session),
	}
}

// CreateSession 创建新的用户会话。
//
// 返回值：新创建的会话实例。
//
// 创建流程：
//  1. 生成唯一的会话 ID
//  2. 初始化会话变量存储
//  3. 记录创建时间
//  4. 加入会话存储
//
// 并发安全：此方法使用写锁保护会话存储。
func (sm *SessionManager) CreateSession() *model.Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session := &model.Session{
		ID:        uuid.New().String(),
		Variables: make(map[string]interface{}),
		CreatedAt: time.Now(),
	}
	sm.sessions[session.ID] = session
	log.Printf("[Session] Created session: %s", session.ID[:8])
	return session
}

// GetSession 根据会话 ID 获取会话实例。
//
// 参数说明：
//   - sessionID: 会话唯一标识
//
// 返回值：
//   - *model.Session: 会话实例
//   - bool: 是否存在
//
// 并发安全：此方法使用读锁，允许并发读取。
func (sm *SessionManager) GetSession(sessionID string) (*model.Session, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	session, ok := sm.sessions[sessionID]
	return session, ok
}

// UpdateSession 更新会话变量。
//
// 参数说明：
//   - sessionID: 会话 ID
//   - updates: 要更新的变量键值对
//
// 返回值：
//   - error: 会话不存在时返回 ErrSessionNotFound
//
// 用途：在会话中存储上下文信息，如用户偏好、中间结果等。
//
// 并发安全：此方法使用写锁保护会话状态。
func (sm *SessionManager) UpdateSession(sessionID string, updates map[string]interface{}) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session, ok := sm.sessions[sessionID]
	if !ok {
		return model.ErrSessionNotFound
	}

	for k, v := range updates {
		session.Variables[k] = v
	}

	return nil
}

// SetSandbox 设置会话关联的沙箱 ID。
//
// 参数说明：
//   - sessionID: 会话 ID
//   - sandboxID: 沙箱 ID
//
// 用途：建立会话与沙箱的一对一关联，便于后续操作。
//
// 并发安全：此方法使用写锁保护会话状态。
func (sm *SessionManager) SetSandbox(sessionID, sandboxID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if session, ok := sm.sessions[sessionID]; ok {
		session.SandboxID = sandboxID
	}
}

// GetSandboxID 获取会话关联的沙箱 ID。
//
// 参数说明：
//   - sessionID: 会话 ID
//
// 返回值：沙箱 ID，如果会话不存在或未关联沙箱则返回空字符串。
//
// 并发安全：此方法使用读锁，允许并发读取。
func (sm *SessionManager) GetSandboxID(sessionID string) string {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	if session, ok := sm.sessions[sessionID]; ok {
		return session.SandboxID
	}
	return ""
}

// DeleteSession 删除指定的会话。
//
// 参数说明：
//   - sessionID: 要删除的会话 ID
//
// 返回值：
//   - error: 会话不存在时返回 ErrSessionNotFound
//
// 注意：删除会话不会自动销毁关联的沙箱，需要调用者手动处理。
//
// 并发安全：此方法使用写锁保护会话存储。
func (sm *SessionManager) DeleteSession(sessionID string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, ok := sm.sessions[sessionID]; !ok {
		return model.ErrSessionNotFound
	}

	delete(sm.sessions, sessionID)
	log.Printf("[Session] Deleted session: %s", sessionID[:8])
	return nil
}

// CleanupExpired 清理过期的会话。
//
// 过期条件：会话创建时间超过配置的 Timeout。
//
// 用途：定期调用以释放内存，避免会话无限增长。
//
// 并发安全：此方法使用写锁保护会话存储。
func (sm *SessionManager) CleanupExpired() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	timeout := time.Duration(sm.cfg.Session.Timeout) * time.Second
	now := time.Now()

	for id, session := range sm.sessions {
		if now.Sub(session.CreatedAt) > timeout {
			delete(sm.sessions, id)
			log.Printf("[Session] Cleanup expired session: %s", id[:8])
		}
	}
}

// StartCleanupTicker 启动定期清理过期会话的后台任务。
//
// 参数说明：
//   - ctx: 上下文，用于控制退出
//
// 运行方式：每分钟执行一次清理检查。
//
// 使用方式：应在服务启动时在独立的 goroutine 中调用：
//
//	go sm.StartCleanupTicker(ctx)
//
// 并发安全：此方法会定期修改会话存储，使用写锁保护。
func (sm *SessionManager) StartCleanupTicker(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			sm.CleanupExpired()
		case <-ctx.Done():
			return
		}
	}
}
