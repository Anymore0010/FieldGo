package standquery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ClientConfig is the OpenAI-compatible LLM connection configuration.
type ClientConfig struct {
	BaseURL    string
	Model      string
	APIKey     string
	Timeout    time.Duration
	MaxRetries int
}

// Client calls a chat/completions endpoint.
type Client struct {
	cfg  ClientConfig
	http *http.Client
}

// NewClient builds a client. Timeout defaults to 60s and MaxRetries to 2.
func NewClient(cfg ClientConfig) *Client {
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if cfg.Timeout <= 0 {
		cfg.Timeout = 60 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 2
	}
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

// Config returns the client's configuration.
func (c *Client) Config() ClientConfig { return c.cfg }

type chatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
	Stream      bool          `json:"stream"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content any `json:"content"`
		} `json:"message"`
		Text string `json:"text"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

// Chat sends messages and returns the assistant text. Network errors, 429 and
// 5xx responses are retried a bounded number of times.
func (c *Client) Chat(ctx context.Context, messages []ChatMessage) (string, error) {
	if c.cfg.BaseURL == "" {
		return "", fmt.Errorf("未配置 LLM base URL")
	}
	if c.cfg.Model == "" {
		return "", fmt.Errorf("未配置 LLM model")
	}
	endpoint := c.cfg.BaseURL
	if !strings.HasSuffix(endpoint, "/chat/completions") {
		endpoint += "/chat/completions"
	}
	body, err := json.Marshal(chatRequest{
		Model:       c.cfg.Model,
		Messages:    messages,
		Temperature: 0,
		Stream:      false,
	})
	if err != nil {
		return "", err
	}
	var lastErr error
	attempts := c.cfg.MaxRetries + 1
	for attempt := range attempts {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if err != nil {
			return "", err
		}
		req.Header.Set("Content-Type", "application/json")
		if c.cfg.APIKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
		}
		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			if attempt+1 < attempts {
				if err := sleepBackoff(ctx, attempt); err != nil {
					return "", err
				}
				continue
			}
			return "", fmt.Errorf("LLM 请求失败：%w", lastErr)
		}
		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = readErr
			if attempt+1 < attempts {
				if err := sleepBackoff(ctx, attempt); err != nil {
					return "", err
				}
				continue
			}
			return "", fmt.Errorf("读取 LLM 响应失败：%w", lastErr)
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("HTTP %d：%s", resp.StatusCode, truncate(strings.TrimSpace(string(raw)), 200))
			if attempt+1 < attempts {
				if err := sleepBackoff(ctx, attempt); err != nil {
					return "", err
				}
				continue
			}
			return "", fmt.Errorf("LLM 服务错误（%w）", lastErr)
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			msg := strings.TrimSpace(string(raw))
			var parsed chatResponse
			if json.Unmarshal(raw, &parsed) == nil && parsed.Error != nil && parsed.Error.Message != "" {
				msg = parsed.Error.Message
			}
			return "", fmt.Errorf("LLM 返回 HTTP %d：%s", resp.StatusCode, truncate(msg, 300))
		}
		var parsed chatResponse
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return "", fmt.Errorf("LLM 响应不是合法 JSON：%w", err)
		}
		if parsed.Error != nil && parsed.Error.Message != "" {
			return "", fmt.Errorf("LLM 返回错误：%s", parsed.Error.Message)
		}
		if len(parsed.Choices) == 0 {
			return "", fmt.Errorf("LLM 响应缺少 choices")
		}
		content := contentText(parsed.Choices[0].Message.Content)
		if strings.TrimSpace(content) == "" {
			content = parsed.Choices[0].Text
		}
		if strings.TrimSpace(content) == "" {
			return "", fmt.Errorf("LLM 响应内容为空")
		}
		return content, nil
	}
	return "", fmt.Errorf("LLM 请求失败：%v", lastErr)
}

func contentText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case []any:
		var b strings.Builder
		for _, part := range x {
			if m, ok := part.(map[string]any); ok {
				if t, ok := m["text"].(string); ok {
					b.WriteString(t)
				}
			} else if s, ok := part.(string); ok {
				b.WriteString(s)
			}
		}
		return b.String()
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

func sleepBackoff(ctx context.Context, attempt int) error {
	d := time.Duration(200*(1<<attempt)) * time.Millisecond
	if d > 2*time.Second {
		d = 2 * time.Second
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// ParseLabel extracts {"type":"...","stand_query":"..."} from model output,
// tolerating ```json fences and surrounding prose.
func ParseLabel(content string) (Label, error) {
	text := strings.TrimSpace(content)
	if strings.HasPrefix(text, "```") {
		text = strings.TrimPrefix(text, "```")
		if nl := strings.IndexAny(text, "\r\n"); nl >= 0 {
			text = text[nl+1:]
		}
		if i := strings.LastIndex(text, "```"); i >= 0 {
			text = text[:i]
		}
		text = strings.TrimSpace(text)
	}
	raw := text
	if !strings.HasPrefix(raw, "{") {
		start := strings.Index(raw, "{")
		end := strings.LastIndex(raw, "}")
		if start < 0 || end <= start {
			return Label{}, fmt.Errorf("模型输出中找不到 JSON 对象")
		}
		raw = raw[start : end+1]
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &obj); err != nil {
		return Label{}, fmt.Errorf("模型输出 JSON 解析失败：%w", err)
	}
	var label Label
	if v, ok := obj["type"]; ok {
		if err := json.Unmarshal(v, &label.Type); err != nil {
			return Label{}, fmt.Errorf("模型输出 type 必须是字符串")
		}
	}
	if v, ok := obj["stand_query"]; ok {
		if err := json.Unmarshal(v, &label.StandQuery); err != nil {
			return Label{}, fmt.Errorf("模型输出 stand_query 必须是字符串")
		}
	} else {
		return Label{}, fmt.Errorf("模型输出缺少 stand_query 字段")
	}
	return label, nil
}
