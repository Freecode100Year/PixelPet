package backup

import (
	"pixelpet/brain"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// ============================================================================
// 配置 —— 放在存档同目录的 config.json。
//
// 安全铁律:API Key 和 GitHub Token 只存在配置文件里,【绝不进二进制】。
// 留空即降级:无 LLM 配置 -> 用 RuleBrain;无 GitHub 配置 -> 仅本地存档。
// ============================================================================

const configFile = "config.json"

type Config struct {
	// 对话:留空则使用 RuleBrain(默认,零依赖)
	LLM *brain.LLMConfig `json:"llm,omitempty"`

	// 备份:存档每日上云续命
	GitHub GitHubConfig `json:"github"`

	// 行为调参
	MaxProactivePerDay int `json:"max_proactive_per_day"` // 默认 3

	// 运行时记录(非用户编辑)
	LastBackup time.Time `json:"last_backup"`
}

// DefaultConfig 返回安全默认值:RuleBrain + 不开 GitHub + 低打扰。
func DefaultConfig() Config {
	return Config{
		LLM:                nil,
		GitHub:             GitHubConfig{Enabled: false, Branch: "main", Path: "save.json"},
		MaxProactivePerDay: 3,
	}
}

func configPath() (string, error) {
	dir, err := SaveDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFile), nil
}

// LoadConfig 读配置;不存在则写入并返回默认配置。
func LoadConfig() (Config, error) {
	path, err := configPath()
	if err != nil {
		return DefaultConfig(), err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		cfg := DefaultConfig()
		_ = SaveConfig(cfg)
		return cfg, nil
	}
	if err != nil {
		return DefaultConfig(), err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), err
	}
	if cfg.MaxProactivePerDay == 0 {
		cfg.MaxProactivePerDay = 3
	}
	return cfg, nil
}

// SaveConfig 持久化配置(如更新 LastBackup)。
func SaveConfig(cfg Config) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600) // 0600:含敏感 token,仅本人可读
}
