package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"industry-intel-crawler/internal/config"
	"industry-intel-crawler/internal/model"
)

type Client struct {
	cfg    config.Settings
	client *http.Client
}

type EventEnrichment struct {
	Summary      string            `json:"summary"`
	Importance   string            `json:"importance"`
	Sentiment    string            `json:"sentiment"`
	RegionName   string            `json:"region_name"`
	IndustryCode string            `json:"industry_code"`
	IndustryName string            `json:"industry_name"`
	CompanyName  string            `json:"company_name"`
	Structured   map[string]string `json:"structured"`
}

func NewClient(cfg config.Settings) *Client {
	return &Client{
		cfg: cfg,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Enabled() bool {
	return strings.TrimSpace(c.cfg.OpenAIAPIKey) != ""
}

func (c *Client) EnrichEvent(ctx context.Context, event model.IntelligenceEvent) (model.IntelligenceEvent, error) {
	if !c.Enabled() {
		return event, nil
	}

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"summary":       map[string]any{"type": "string"},
			"importance":    map[string]any{"type": "string", "enum": []string{"low", "normal", "high"}},
			"sentiment":     map[string]any{"type": "string", "enum": []string{"positive", "neutral", "negative"}},
			"region_name":   map[string]any{"type": "string"},
			"industry_code": map[string]any{"type": "string"},
			"industry_name": map[string]any{"type": "string"},
			"company_name":  map[string]any{"type": "string"},
			"structured": map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"type": "string"},
			},
		},
		"required": []string{
			"summary",
			"importance",
			"sentiment",
			"region_name",
			"industry_code",
			"industry_name",
			"company_name",
			"structured",
		},
		"additionalProperties": false,
	}

	prompt := buildPrompt(event)
	payload := map[string]any{
		"model": c.cfg.OpenAIModel,
		"reasoning": map[string]any{
			"effort": c.cfg.OpenAIReasoning,
		},
		"input": []map[string]any{
			{
				"role":    "developer",
				"content": "Extract structured intelligence from Chinese industry articles. Always return JSON matching the provided schema.",
			},
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"text": map[string]any{
			"format": map[string]any{
				"type":        "json_schema",
				"name":        "event_enrichment",
				"strict":      true,
				"description": "Structured event enrichment",
				"schema":      schema,
			},
		},
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return event, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.OpenAIBaseURL, "/")+"/responses", bytes.NewReader(raw))
	if err != nil {
		return event, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.OpenAIAPIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return event, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return event, fmt.Errorf("openai responses status=%d", resp.StatusCode)
	}

	var parsed map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return event, err
	}

	text, ok := firstText(parsed)
	if !ok {
		return event, fmt.Errorf("openai responses missing text output")
	}

	var enrichment EventEnrichment
	if err := json.Unmarshal([]byte(text), &enrichment); err != nil {
		return event, err
	}

	if enrichment.Summary != "" {
		event.Summary = enrichment.Summary
	}
	if enrichment.Importance != "" {
		event.Importance = enrichment.Importance
	}
	if enrichment.Sentiment != "" {
		event.Sentiment = enrichment.Sentiment
	}
	if enrichment.RegionName != "" {
		event.RegionName = enrichment.RegionName
	}
	if enrichment.IndustryCode != "" {
		event.IndustryCode = enrichment.IndustryCode
	}
	if enrichment.IndustryName != "" {
		event.IndustryName = enrichment.IndustryName
	}
	if enrichment.CompanyName != "" {
		event.CompanyName = enrichment.CompanyName
	}
	if len(enrichment.Structured) > 0 {
		structuredRaw, err := json.Marshal(enrichment.Structured)
		if err == nil {
			event.Content = string(structuredRaw)
		}
	}
	return event, nil
}

func buildPrompt(event model.IntelligenceEvent) string {
	return fmt.Sprintf(
		"事件类型: %s\n标题: %s\n摘要候选: %s\n行业编码: %s\n行业名称: %s\n公司名称: %s\n地区: %s\n来源: %s\n链接: %s\n请输出 JSON，完成摘要、重要性、情绪、地区和结构化字段抽取。对于 funding_mna，请尽量在 structured 中给出 deal_type、amount、currency、counterparty、stage。对于 company_sentiment 和 company_update，请尽量给出 topic、signal、entities。",
		event.EventType,
		event.Title,
		event.Summary,
		event.IndustryCode,
		event.IndustryName,
		event.CompanyName,
		event.RegionName,
		event.SourceName,
		event.SourceURL,
	)
}

func firstText(value any) (string, bool) {
	switch v := value.(type) {
	case map[string]any:
		if outputText, ok := v["output_text"].(string); ok && strings.TrimSpace(outputText) != "" {
			return outputText, true
		}
		if text, ok := v["text"].(string); ok && strings.TrimSpace(text) != "" {
			return text, true
		}
		for _, child := range v {
			if text, ok := firstText(child); ok {
				return text, true
			}
		}
	case []any:
		for _, child := range v {
			if text, ok := firstText(child); ok {
				return text, true
			}
		}
	}
	return "", false
}
