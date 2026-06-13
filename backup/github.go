package backup

import (
	"bytes"
	"pixelpet/pet"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ============================================================================
// GitHub 每日备份 —— "没有人能接受养了两个月的宠物因为电脑崩溃就死了。"
//
// 这是整个项目最重要的安全感来源。每天把完整存档推到【用户自己的私有仓库】,
// 换电脑拉下来,宠物原样复活:性格、亲密度、年龄、长相、历代墓碑全都在。
//
// 设计:
//   - 本地优先,GitHub 是灾备副本。断网照样养,下次启动重试。
//   - 走 GitHub Contents API,只需一个私有仓库 + Personal Access Token。
//   - Token 放配置文件,绝不进二进制。
//   - 全程异步静默,失败绝不影响游戏。
//   - commit message 自动带状态,提交历史 = 这只宠物的编年史。
// ============================================================================

type GitHubConfig struct {
	Enabled bool   `json:"enabled"`
	Owner   string `json:"owner"`   // GitHub 用户名
	Repo    string `json:"repo"`    // 私有仓库名,如 "my-pet-backup"
	Path    string `json:"path"`    // 仓库内路径,如 "save.json"
	Token   string `json:"token"`   // Personal Access Token(repo 权限)
	Branch  string `json:"branch"`  // 默认 "main"
}

const minBackupInterval = 24 * time.Hour

// ShouldBackup 判断距上次备份是否已满 24 小时。
func ShouldBackup(lastBackup time.Time) bool {
	return time.Since(lastBackup) >= minBackupInterval
}

// BackupAsync 异步备份,绝不阻塞调用方。结果通过回调返回(可为 nil)。
func BackupAsync(cfg GitHubConfig, save *pet.SaveData, done func(error)) {
	go func() {
		err := Backup(cfg, save)
		if done != nil {
			done(err)
		}
	}()
}

// Backup 同步执行一次备份(PUT 到 GitHub Contents API)。
func Backup(cfg GitHubConfig, save *pet.SaveData) error {
	if !cfg.Enabled {
		return nil
	}
	if cfg.Token == "" || cfg.Owner == "" || cfg.Repo == "" {
		return fmt.Errorf("github backup not configured")
	}
	if cfg.Branch == "" {
		cfg.Branch = "main"
	}
	if cfg.Path == "" {
		cfg.Path = "save.json"
	}

	content, err := json.MarshalIndent(save, "", "  ")
	if err != nil {
		return err
	}

	// 先查现有文件拿 sha(更新已存在文件时 GitHub 要求带 sha)
	sha, _ := getFileSHA(cfg)

	body := map[string]any{
		"message": commitMessage(save),
		"content": base64.StdEncoding.EncodeToString(content),
		"branch":  cfg.Branch,
	}
	if sha != "" {
		body["sha"] = sha
	}
	buf, _ := json.Marshal(body)

	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s",
		cfg.Owner, cfg.Repo, cfg.Path)
	req, err := http.NewRequest("PUT", url, bytes.NewReader(buf))
	if err != nil {
		return err
	}
	setGitHubHeaders(req, cfg.Token)

	resp, err := httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("github backup failed %d: %s", resp.StatusCode, string(b))
	}
	return nil
}

// Restore 从 GitHub 拉取存档(新电脑首次启动的复活流程)。
func Restore(cfg GitHubConfig) (*pet.SaveData, error) {
	if cfg.Branch == "" {
		cfg.Branch = "main"
	}
	if cfg.Path == "" {
		cfg.Path = "save.json"
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s",
		cfg.Owner, cfg.Repo, cfg.Path, cfg.Branch)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	setGitHubHeaders(req, cfg.Token)

	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("github restore failed %d: %s", resp.StatusCode, string(b))
	}

	var meta struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, err
	}
	raw, err := base64.StdEncoding.DecodeString(stripNewlines(meta.Content))
	if err != nil {
		return nil, err
	}
	var save pet.SaveData
	if err := json.Unmarshal(raw, &save); err != nil {
		return nil, err
	}
	return &save, nil
}

// commitMessage 生成带状态的提交信息 —— 提交历史就是宠物的成长日记。
//
//	backup: Day 47 · 亲密度82 · 恶魔阵营 · 健康
func commitMessage(s *pet.SaveData) string {
	health := "健康"
	if s.Stats.Health < 30 {
		health = "生病"
	} else if !s.Stats.Alive {
		health = "已离世"
	}
	factionCN := map[string]string{
		pet.FactionAngel: "天使阵营",
		pet.FactionDemon: "恶魔阵营",
		pet.FactionChaos: "混沌形态",
	}[s.Faction.Alignment]

	return fmt.Sprintf("backup: Day %d · 亲密度%.0f · %s · %s",
		s.Stats.AgeDays, s.Stats.Intimacy, factionCN, health)
}

func getFileSHA(cfg GitHubConfig) (string, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s",
		cfg.Owner, cfg.Repo, cfg.Path, cfg.Branch)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	setGitHubHeaders(req, cfg.Token)
	resp, err := httpClient().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("no existing file")
	}
	var meta struct {
		SHA string `json:"sha"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return "", err
	}
	return meta.SHA, nil
}

func setGitHubHeaders(req *http.Request, token string) {
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("Content-Type", "application/json")
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func stripNewlines(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\n' && s[i] != '\r' {
			out = append(out, s[i])
		}
	}
	return string(out)
}
