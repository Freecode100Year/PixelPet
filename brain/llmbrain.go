package brain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"pixelpet/locale"
	"pixelpet/pet"
	"time"
)

type LLMConfig struct {
	BaseURL   string `json:"base_url"`
	APIKey    string `json:"api_key"`
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
	TimeoutMs int    `json:"timeout_ms"`
}

type LLMBrain struct {
	cfg      LLMConfig
	client   *http.Client
	fallback Brain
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
		if b.fallback != nil {
			return b.fallback.Speak(ctx)
		}
		return "..."
	}
	return reply
}

func (b *LLMBrain) callLLM(c Context) (string, error) {
	system := PersonaDescription(c.Save)
	user := buildSituation(c)

	reqBody := map[string]any{
		"model":      b.cfg.Model,
		"max_tokens": b.cfg.MaxTokens,
		"messages": []map[string]string{
			{"role": "system", "content": system + locale.T("llm_system_suffix")},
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

func buildSituation(c Context) string {
	s := c.Save.Stats
	situation := fmt.Sprintf(locale.T("llm_scene"), triggerDesc(c.Trigger))
	situation += fmt.Sprintf(locale.T("llm_stats"),
		s.Hunger, s.Mood, s.Health, s.Intimacy, s.AgeDays)
	if c.Hour >= 23 || c.Hour < 5 {
		situation += locale.T("llm_night")
	}
	if c.OfflineMsg != "" {
		situation += locale.T("llm_owner_back") + c.OfflineMsg
	}
	return situation
}

func triggerDesc(t string) string {
	switch t {
	case TriggerClicked:
		return locale.T("llm_trigger_clicked")
	case TriggerHungry:
		return locale.T("llm_trigger_hungry")
	case TriggerGreeting:
		return locale.T("llm_trigger_greeting")
	case TriggerIdleTalk:
		return locale.T("llm_trigger_idle")
	case TriggerStateShift:
		return locale.T("llm_trigger_state_shift")
	case TriggerRefuse:
		return locale.T("llm_trigger_refuse")
	}
	return locale.T("llm_trigger_default")
}

var _ = pet.FactionDemon
