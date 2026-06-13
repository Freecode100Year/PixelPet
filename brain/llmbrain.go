package brain

import (
	"bytes"
	"context"
	"pixelpet/pet"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// ============================================================================
// LLMBrain —— 可选大脑。把性格向量塞进 system prompt,生成有性格、能引用记忆的话。
//
// 一套 OpenAI 兼容配置通吃两种场景:
//   云端:BaseURL=https://api.anthropic.com/...(或任意兼容端点),填 APIKey
//   本地:BaseURL=http://localhost:11434/v1(Ollama),无需 key,免费离线
//
// 安全:APIKey 来自配置文件,绝不进二进制。留空则上层根本不会构造 LLMBrain。
//
// 可靠性:Speak 内部带超时;失败时【静默回退】到 fallback(RuleBrain),
//         游戏循环永不阻塞、永不因为网络问题卡住。
// ============================================================================

type LLMConfig struct {
	BaseURL   string `json:"base_url"`   // OpenAI 兼容端点
	APIKey    string `json:"api_key"`    // 云端需要;本地 Ollama 留空
	Model     string `json:"model"`      // 如 "claude-haiku" / "qwen2.5:3b"
	MaxTokens int    `json:"max_tokens"` // 建议 <=100,省成本
	TimeoutMs int    `json:"timeout_ms"` // 建议 3000
}

type LLMBrain struct {
	cfg      LLMConfig
	client   *http.Client
	fallback Brain // 失败时回退,通常是 RuleBrain
}

func NewLLMBrain(cfg LLMConfig, fallback Brain) *LLMBrain {
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 100
	}
	if cfg.TimeoutMs == 0 {
		cfg.TimeoutMs = 3000
	}
	return &LLMBrain{
		cfg:      cfg,
		client:   &http.Client{Timeout: time.Duration(cfg.TimeoutMs) * time.Millisecond},
		fallback: fallback,
	}
}

func (b *LLMBrain) Name() string { return "LLMBrain(" + b.cfg.Model + ")" }

func (b *LLMBrain) Speak(ctx Context) string {
	reply, err := b.callLLM(ctx)
	if err != nil || reply == "" {
		// 静默回退:性格不变(fallback 也读同一性格向量),用户无感
		if b.fallback != nil {
			return b.fallback.Speak(ctx)
		}
		return "……"
	}
	return reply
}

// callLLM 构造极简 prompt 并请求 OpenAI 兼容 /chat/completions。
func (b *LLMBrain) callLLM(c Context) (string, error) {
	system := PersonaDescription(c.Save)
	user := buildSituation(c)

	reqBody := map[string]any{
		"model":      b.cfg.Model,
		"max_tokens": b.cfg.MaxTokens,
		"messages": []map[string]string{
			{"role": "system", "content": system + " 请只用一句话回应,20字以内,符合你的性格语气。"},
			{"role": "user", "content": user},
		},
	}
	buf, _ := json.Marshal(reqBody)

	reqCtx, cancel := context.WithTimeout(context.Background(),
		time.Duration(b.cfg.TimeoutMs)*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, "POST",
		b.cfg.BaseURL+"/chat/completions", bytes.NewReader(buf))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+b.cfg.APIKey)
	}

	resp, err := b.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("llm status %d: %s", resp.StatusCode, string(body))
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("no choices")
	}
	return out.Choices[0].Message.Content, nil
}

// buildSituation 把当前情境压缩成最小上下文(省 token 的关键)。
func buildSituation(c Context) string {
	s := c.Save.Stats
	situation := fmt.Sprintf("场景:%s。", triggerCN(c.Trigger))
	situation += fmt.Sprintf("当前状态:饥饿%.0f 心情%.0f 健康%.0f 亲密度%.0f,年龄%d天。",
		s.Hunger, s.Mood, s.Health, s.Intimacy, s.AgeDays)
	if c.Hour >= 23 || c.Hour < 5 {
		situation += "现在是深夜。"
	}
	if c.OfflineMsg != "" {
		situation += "主人刚回来,你想表达:" + c.OfflineMsg
	}
	return situation
}

func triggerCN(t string) string {
	switch t {
	case TriggerClicked:
		return "主人点了你"
	case TriggerHungry:
		return "你饿了"
	case TriggerGreeting:
		return "主人回来了"
	case TriggerIdleTalk:
		return "你在自言自语"
	case TriggerStateShift:
		return "你的状态发生了变化"
	case TriggerRefuse:
		return "你想拒绝主人"
	}
	return "日常"
}

var _ = pet.FactionDemon
