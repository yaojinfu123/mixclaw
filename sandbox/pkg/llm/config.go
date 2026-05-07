package sandbox

type LLMConfig struct {
	Model   string `yaml:"model" json:"model"`
	APIKey  string `yaml:"api_key" json:"apiKey"`
	APIBase string `yaml:"api_base" json:"apiBase"`
}

type AgentConfig struct {
	Enabled bool      `yaml:"enabled" json:"enabled"`
	LLM     LLMConfig `yaml:"llm" json:"llm"`
}
