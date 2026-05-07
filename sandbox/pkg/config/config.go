package config

import (
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Grpc     GrpcConfig     `yaml:"grpc"`
	Docker   DockerConfig   `yaml:"docker"`
	Pool     PoolConfig     `yaml:"pool"`
	Security SecurityConfig `yaml:"security"`
	Session  SessionConfig  `yaml:"session"`
	Monitor  MonitorConfig  `yaml:"monitor"`
	Log      LogConfig      `yaml:"log"`
	Agent    AgentConfig    `yaml:"agent"`
}

type ServerConfig struct {
	HTTPPort int `yaml:"http_port"`
	GRPCPort int `yaml:"grpc_port"`
}

type GrpcConfig struct {
	MaxRecvMsgSize int `yaml:"max_recv_msg_size"`
	MaxSendMsgSize int `yaml:"max_send_msg_size"`
}

type DockerConfig struct {
	Host            string            `yaml:"host"`
	Images          map[string]string `yaml:"images"`
	NetworkName     string            `yaml:"network_name"`
	PullPolicy      string            `yaml:"pull_policy"`
	ContainerPrefix string            `yaml:"container_prefix"`
	WorkDir         string            `yaml:"work_dir"`
	TempDir         string            `yaml:"temp_dir"`
}

type PoolConfig struct {
	InitialSize    int `yaml:"initial_size"`
	MaxSize        int `yaml:"max_size"`
	MinIdle        int `yaml:"min_idle"`
	MaxIdle        int `yaml:"max_idle"`
	IdleTimeout    int `yaml:"idle_timeout"`
	AcquireTimeout int `yaml:"acquire_timeout"`
}

type SecurityConfig struct {
	ExecutionTimeout   int    `yaml:"execution_timeout"`
	MaxCPUPerContainer int    `yaml:"max_cpu_per_container"`
	MaxMemoryMB        int    `yaml:"max_memory_mb"`
	MaxDiskMB          int    `yaml:"max_disk_mb"`
	NetworkDisabled    bool   `yaml:"network_disabled"`
	SeccompProfile     string `yaml:"seccomp_profile"`
	RateLimitQPS       int    `yaml:"rate_limit_qps"`
	RateLimitBurst     int    `yaml:"rate_limit_burst"`
}

type SessionConfig struct {
	Timeout         int `yaml:"timeout"`
	MaxActive       int `yaml:"max_active"`
	CleanupInterval int `yaml:"cleanup_interval"`
}

type MonitorConfig struct {
	Enabled         bool   `yaml:"enabled"`
	MetricsPath     string `yaml:"metrics_path"`
	QPSWindowSize   int    `yaml:"qps_window_size"`
	CollectInterval int    `yaml:"collect_interval"`
}

type LogConfig struct {
	Level              string `yaml:"level"`
	Format             string `yaml:"format"`
	AgentLogPath       string `yaml:"agent_log_path"`
	AgentLogMaxEntries int    `yaml:"agent_log_max_entries"`
	EnableConsole      bool   `yaml:"enable_console"`
}

type LLMConfig struct {
	Model   string `yaml:"model" json:"model"`
	APIKey  string `yaml:"api_key" json:"apiKey"`
	APIBase string `yaml:"api_base" json:"apiBase"`
}

type AgentConfig struct {
	Enabled bool      `yaml:"enabled" json:"enabled"`
	LLM     LLMConfig `yaml:"llm" json:"llm"`
}

var (
	globalConfig *Config
	configOnce   sync.Once
)

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func SetGlobalConfig(cfg *Config) {
	configOnce.Do(func() {
		globalConfig = cfg
	})
}

func GetGlobalConfig() *Config {
	return globalConfig
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			HTTPPort: 8080,
			GRPCPort: 50051,
		},
		Grpc: GrpcConfig{
			MaxRecvMsgSize: 10 * 1024 * 1024,
			MaxSendMsgSize: 10 * 1024 * 1024,
		},
		Docker: DockerConfig{
			Host:            "",
			NetworkName:     "mixclaw-sandbox",
			PullPolicy:      "missing",
			ContainerPrefix: "mixclaw-sb",
			WorkDir:         "/workspace",
			TempDir:         "/tmp/mixclaw",
			Images: map[string]string{
				"python":     "mixclaw/sandbox-python:latest",
				"javascript": "mixclaw/sandbox-nodejs:latest",
				"go":         "mixclaw/sandbox-golang:latest",
				"java":       "mixclaw/sandbox-java:latest",
			},
		},
		Pool: PoolConfig{
			InitialSize:    3,
			MaxSize:        50,
			MinIdle:        2,
			MaxIdle:        10,
			IdleTimeout:    300,
			AcquireTimeout: 30,
		},
		Security: SecurityConfig{
			ExecutionTimeout:   120,
			MaxCPUPerContainer: 2,
			MaxMemoryMB:        1024,
			MaxDiskMB:          100,
			NetworkDisabled:    false,
			RateLimitQPS:       100,
			RateLimitBurst:     200,
		},
		Session: SessionConfig{
			Timeout:         600,
			MaxActive:       1000,
			CleanupInterval: 60,
		},
		Monitor: MonitorConfig{
			Enabled:         true,
			MetricsPath:     "/metrics",
			QPSWindowSize:   60,
			CollectInterval: 5,
		},
		Log: LogConfig{
			Level:              "info",
			Format:             "json",
			AgentLogPath:       "logs/agent.log",
			AgentLogMaxEntries: 1000,
			EnableConsole:      true,
		},
		Agent: AgentConfig{
			Enabled: true,
			LLM: LLMConfig{
				Model:   "deepseek-chat",
				APIKey:  "",
				APIBase: "https://api.deepseek.com",
			},
		},
	}
}

func (c *Config) GetExecutionTimeout() int {
	if c.Security.ExecutionTimeout <= 0 {
		return 120
	}
	return c.Security.ExecutionTimeout
}
