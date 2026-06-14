package backup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"pixelpet/brain"
	"pixelpet/platform"
	"time"
)

const configFile = "config.json"

type Config struct {
	LLM                *brain.LLMConfig `json:"llm,omitempty"`
	GitHub             GitHubConfig     `json:"github"`
	MaxProactivePerDay int              `json:"max_proactive_per_day"`
	Lang               string           `json:"lang"`
	LastBackup         time.Time        `json:"last_backup"`
}

func DefaultConfig() Config {
	return Config{
		LLM:                nil,
		GitHub:             GitHubConfig{Enabled: false, Branch: "main", Path: "save.json"},
		MaxProactivePerDay: 3,
		Lang:               platform.SystemLanguage(),
	}
}

func configPath() (string, error) {
	dir, err := SaveDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFile), nil
}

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
	if cfg.Lang == "" {
		cfg.Lang = platform.SystemLanguage()
	}
	return cfg, nil
}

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
