package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	fault "examgo/internal/platform/errors"
	"io"
	"net/http"
	"time"
)

// Config keeps the existing configs table shared by grading and question generation.
type Config struct {
	ID         int
	URL, Model string
	Enabled    bool
	NoKey      bool
	Secret     string `json:"-"`
}

var client = &http.Client{Timeout: 28 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func Complete(ctx context.Context, cfg Config, system string, input, output any) error {
	if !cfg.NoKey && cfg.Secret == "" {
		return fault.Invalid("请先在 AI 配置中填写密钥或选择免密服务")
	}
	data, e := json.Marshal(input)
	if e != nil {
		return e
	}
	body, e := json.Marshal(map[string]any{"model": cfg.Model, "messages": []map[string]string{
		{"role": "system", "content": system}, {"role": "user", "content": string(data)}}, "response_format": map[string]string{"type": "json_object"}})
	if e != nil {
		return e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", cfg.URL+"/chat/completions", bytes.NewReader(body))
	if e != nil {
		return fault.Invalid("请检查 AI 服务地址")
	}
	req.Header.Set("Content-Type", "application/json")
	if !cfg.NoKey {
		req.Header.Set("Authorization", "Bearer "+cfg.Secret)
	}
	resp, e := client.Do(req)
	if e != nil {
		if errors.Is(e, context.DeadlineExceeded) {
			return fault.Invalid("AI 请求超时，请减少题量后重试")
		}
		return fault.Invalid("无法连接 AI 服务，请检查地址和网络")
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return fault.Invalid("AI 服务认证失败，请检查密钥")
	}
	if resp.StatusCode != 200 {
		return fault.Invalid("AI 请求失败，请检查模型、额度和接口兼容性")
	}
	var out struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out) != nil || len(out.Choices) == 0 || json.Unmarshal([]byte(out.Choices[0].Message.Content), output) != nil {
		return fault.Invalid("AI 返回格式无效，请重试或更换模型")
	}
	return nil
}
