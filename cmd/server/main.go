package main

import (
    "context"
    "encoding/json"
    "net/http"
    "time"

    "devagent/internal/config"
    "devagent/internal/llm"

    "github.com/sirupsen/logrus"
)

func main() {
    // 加载环境变量（.env 或 .evn）
    config.LoadEnv()

    // 初始化日志
    logrus.SetLevel(logrus.InfoLevel)

    // 初始化 LLM 客户端
    client, err := llm.NewFromEnv()
    if err != nil {
        logrus.WithError(err).Fatal("LLM 客户端初始化失败，请检查 .env/.evn 配置")
    }

    // 简单示例接口：/api/llm/test?p=你好
    http.HandleFunc("/api/llm/test", func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "application/json")
        prompt := r.URL.Query().Get("p")
        if prompt == "" {
            prompt = "请用一句话自我介绍。"
        }

        ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
        defer cancel()

        text, err := client.Generate(ctx, prompt)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }

        _ = json.NewEncoder(w).Encode(map[string]string{
            "prompt":  prompt,
            "answer":  text,
        })
    })

    addr := ":8080"
    logrus.WithField("addr", addr).Info("服务器已启动")
    if err := http.ListenAndServe(addr, nil); err != nil {
        logrus.WithError(err).Fatal("服务器启动失败")
    }
}