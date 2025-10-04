package llm

import (
    "context"
    "fmt"
    "strings"

    "devagent/internal/config"

    "github.com/sirupsen/logrus"
    "github.com/tmc/langchaingo/llms"
    "github.com/tmc/langchaingo/llms/openai"
)

// Client 封装不同大模型提供方，当前实现 OpenAI，可扩展其他厂商
type Client struct {
    llm llms.LLM
}

// NewFromEnv 基于环境变量创建大模型客户端
// 支持环境变量：
//   LLM_PROVIDER: "openai"（默认）
//   OPENAI_API_KEY: OpenAI 的 API Key
//   OPENAI_BASE_URL: 自定义 OpenAI Base URL（如 Azure/OpenAI 代理）
func NewFromEnv() (*Client, error) {
    provider := strings.ToLower(strings.TrimSpace(config.GetDefault("LLM_PROVIDER", "openai")))

    switch provider {
    case "openai", "":
        apiKey := strings.TrimSpace(config.Get("OPENAI_API_KEY"))
        if apiKey == "" {
            return nil, fmt.Errorf("缺少 OPENAI_API_KEY 环境变量")
        }

        opts := []openai.Option{openai.WithAPIKey(apiKey)}
        baseURL := strings.TrimSpace(config.Get("OPENAI_BASE_URL"))
        if baseURL != "" {
            opts = append(opts, openai.WithBaseURL(baseURL))
        }

        o, err := openai.New(opts...)
        if err != nil {
            return nil, err
        }
        return &Client{llm: o}, nil

    default:
        return nil, fmt.Errorf("不支持的 LLM_PROVIDER: %s", provider)
    }
}

// Generate 生成模型回复（简化接口）
func (c *Client) Generate(ctx context.Context, prompt string) (string, error) {
    if c.llm == nil {
        return "", fmt.Errorf("LLM 客户端未初始化")
    }
    text, err := llms.GenerateFromSinglePrompt(ctx, c.llm, prompt)
    if err != nil {
        return "", err
    }
    logrus.WithField("prompt", prompt).Debug("LLM 生成完成")
    return text, nil
}