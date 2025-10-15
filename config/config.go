    package config

    import (
        "fmt"
        "os"
        "path/filepath"

        "gopkg.in/yaml.v3"
    )

    // ProviderConfig 定义每个 DNS 提供商的配置
    type ProviderConfig struct {
        Auth    map[string]string `yaml:"auth,omitempty"`   // 认证信息，随 provider 自定义
        Domains []string          `yaml:"domains"`          // 该 provider 负责的域名
    }

    // Config 定义全局配置
    type Config struct {
        DefaultProvider string                    `yaml:"default_provider"`
        PublicIPURL     string                    `yaml:"public_ip_url"`
        DefaultTTL      int                       `yaml:"default_ttl"`
        Providers       map[string]ProviderConfig `yaml:"providers"`
    }

    // DefaultConfig 示例默认配置
    func DefaultConfig() *Config {
        return &Config{
            DefaultProvider: "cloudflare",
            DefaultTTL:      600,
            Providers: map[string]ProviderConfig{
                "cloudflare": {
                    Auth: map[string]string{
                        "api_token": "your_api_token",
                    },
                    Domains: []string{"example.org"},
                },
                "tencent": {
                    Auth: map[string]string{
                        "secret_id":  "your_secret_id",
                        "secret_key": "your_secret_key",
                    },
                    Domains: []string{"example.com"},
                },
            },
        }
    }

    // Load 读取并解析配置文件，如果文件不存在则创建示例配置
    func Load(path string) (*Config, error) {
        data, err := os.ReadFile(path)
        if err != nil {
            if os.IsNotExist(err) {
                // 创建父目录
                if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
                    return nil, fmt.Errorf("配置文件不存在，尝试创建示例配置文件目录失败")
                }

                // 写入默认示例配置，缩进 2 个空格
                cfg := DefaultConfig()
                file, err := os.Create(path)
                if err != nil {
                    return nil, fmt.Errorf("配置文件不存在，尝试创建示例配置文件失败")
                }
                defer file.Close()

                encoder := yaml.NewEncoder(file)
                encoder.SetIndent(2)
                if err := encoder.Encode(cfg); err != nil {
                    return nil, fmt.Errorf("配置文件不存在，创建示例配置文件后写入失败")
                }

                fmt.Printf("配置文件不存在，已创建示例配置 %s\n", path)
                return cfg, nil
            }
            return nil, err
        }

        var cfg Config
        if err := yaml.Unmarshal(data, &cfg); err != nil {
            return nil, err
        }

        // 如果没有配置默认 TTL，设置为 600
        if cfg.DefaultTTL == 0 {
            cfg.DefaultTTL = 600
        }

        return &cfg, nil
    }

    // GetProvider 获取指定 provider 的配置
    func (c *Config) GetProvider(name string) (*ProviderConfig, error) {
        p, ok := c.Providers[name]
        if !ok {
            return nil, fmt.Errorf("DNS厂商 %s 配置不存在", name)
        }
        return &p, nil
    }
