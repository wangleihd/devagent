package config

import (
    "os"
    "strings"

    "github.com/joho/godotenv"
    "github.com/sirupsen/logrus"
)

// LoadEnv 从项目根目录加载 .env 或 .evn 文件，并允许环境变量覆盖
// 优先级：系统环境变量 > .env > .evn
func LoadEnv() {
    // 尝试加载 .env
    if err := godotenv.Load(".env"); err != nil {
        // 尝试加载 .evn（用户可能使用该扩展名）
        if err2 := godotenv.Load(".evn"); err2 != nil {
            logrus.WithError(err2).Warn("未找到 .env/.evn 配置文件，将仅使用系统环境变量")
        }
    }
}

// Get 返回环境变量字符串值
func Get(key string) string {
    return os.Getenv(key)
}

// GetBool 返回布尔环境变量
func GetBool(key string) bool {
    v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
    return v == "1" || v == "true" || v == "yes" || v == "on"
}

// GetDefault 如果未设置则返回默认值
func GetDefault(key, def string) string {
    v := os.Getenv(key)
    if v == "" {
        return def
    }
    return v
}