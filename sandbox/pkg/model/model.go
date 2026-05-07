package model

import (
	"fmt"
	"sync"
	"time"
)

type ContainerState string

const (
	ContainerStateCreating  ContainerState = "creating"
	ContainerStateHotPool   ContainerState = "hot_pool"
	ContainerStateRunning   ContainerState = "running"
	ContainerStateIdle      ContainerState = "idle"
	ContainerStateCooling   ContainerState = "cooling"
	ContainerStateDestroyed ContainerState = "destroyed"
	ContainerStateError     ContainerState = "error"
)

type PoolLevel int

const (
	PoolLevelL1 PoolLevel = iota + 1
	PoolLevelL2
	PoolLevelL3
)

type ContainerInstance struct {
	mu            sync.RWMutex
	ID            string            `json:"id"`
	ContainerID   string            `json:"container_id"`
	SandboxID     string            `json:"sandbox_id"`
	State         ContainerState    `json:"state"`
	PoolLevel     PoolLevel         `json:"pool_level"`
	Language      string            `json:"language"`
	Image         string            `json:"image"`
	SessionID     string            `json:"session_id"`
	EnvVars       map[string]string `json:"env_vars"`
	HostPort      int               `json:"host_port"`
	CreatedAt     time.Time         `json:"created_at"`
	LastActiveAt  time.Time         `json:"last_active_at"`
	DestroyedAt   *time.Time        `json:"destroyed_at,omitempty"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}

func (c *ContainerInstance) SetState(state ContainerState) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.State = state
	if state == ContainerStateRunning || state == ContainerStateIdle {
		c.LastActiveAt = time.Now()
	}
}

func (c *ContainerInstance) GetState() ContainerState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State
}

func (c *ContainerInstance) IsAvailable() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.State == ContainerStateHotPool || c.State == ContainerStateIdle
}

type ExecutionTask struct {
	mu              sync.RWMutex
	ID              string        `json:"id"`
	SandboxID       string        `json:"sandbox_id"`
	ContainerID     string        `json:"container_id"`
	Code            string        `json:"code"`
	Language        string        `json:"language"`
	Status          string        `json:"status"`
	ExitCode        int           `json:"exit_code"`
	Stdout          string        `json:"stdout"`
	Stderr          string        `json:"stderr"`
	ExecutionTimeMs int64         `json:"execution_time_ms"`
	TimeoutSec      int64         `json:"timeout_sec"`
	Error           string        `json:"error,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	CompletedAt     *time.Time    `json:"completed_at,omitempty"`
}

func (t *ExecutionTask) SetStatus(status string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Status = status
	if status == "completed" || status == "failed" || status == "timeout" {
		now := time.Now()
		t.CompletedAt = &now
	}
}

type Session struct {
	mu           sync.RWMutex
	ID           string                 `json:"id"`
	UserID       string                 `json:"user_id"`
	SandboxID    string                 `json:"sandbox_id"`
	SandboxIDs   []string               `json:"sandbox_ids"`
	Files        map[string]*FileInfo   `json:"files"`
	EnvVars      map[string]string      `json:"env_vars"`
	Variables    map[string]interface{} `json:"variables"`
	CreatedAt    time.Time              `json:"created_at"`
	LastActiveAt time.Time              `json:"last_active_at"`
	ExpiresAt    time.Time              `json:"expires_at"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

var ErrSessionNotFound = fmt.Errorf("session not found")

type FileInfo struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Content  []byte `json:"content"`
	Size     int64  `json:"size"`
	Modified int64  `json:"modified"`
}

func (s *Session) AddSandbox(sandboxID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range s.SandboxIDs {
		if id == sandboxID {
			return
		}
	}
	s.SandboxIDs = append(s.SandboxIDs, sandboxID)
}

func (s *Session) RemoveSandbox(sandboxID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, id := range s.SandboxIDs {
		if id == sandboxID {
			s.SandboxIDs = append(s.SandboxIDs[:i], s.SandboxIDs[i+1:]...)
			return
		}
	}
}

func (s *Session) Touch() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.LastActiveAt = time.Now()
}

func (s *Session) IsExpired() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return time.Now().After(s.ExpiresAt)
}

type Metrics struct {
	TotalContainers     int64 `json:"total_containers"`
	ActiveContainers    int64 `json:"active_containers"`
	IdleContainers      int64 `json:"idle_containers"`
	HotPoolSize         int64 `json:"hot_pool_size"`
	TotalExecutions     int64 `json:"total_executions"`
	SuccessfulExecs     int64 `json:"successful_execs"`
	FailedExecs         int64 `json:"failed_execs"`
	AvgExecutionTimeMs  int64 `json:"avg_execution_time_ms"`
	CurrentQPS          int64 `json:"current_qps"`
	PeakQPS             int64 `json:"peak_qps"`
	TotalSessions       int64 `json:"total_sessions"`
	ActiveSessions      int64 `json:"active_sessions"`
}
