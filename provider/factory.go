// client/select.go
package provider

import (
	"strings"
	"dns/config"

    "fmt"
)

func SelectProvider(cfg *config.Config, domain string) (Provider, error) {
    // 遍历所有厂商
    for name := range cfg.Providers {
        p, _ := cfg.GetProvider(name)
        for _, d := range p.Domains {
            if strings.HasSuffix(domain, d) {
                return newProviderClient(name, *p)
            }
        }
    }

    // 默认厂商
    def, err := cfg.GetProvider(cfg.DefaultProvider)
    if err != nil {
        return nil, err
    }
    return newProviderClient(cfg.DefaultProvider, *def)
}

func GetProviderByName(cfg *config.Config, name string) (Provider, error) {
    if p, ok := cfg.Providers[name]; ok {
        return newProviderClient(name, p)
    }
    return nil, fmt.Errorf("不支持的DNS厂商 %s", name)
}

var providerFactories = map[string]func(config.ProviderConfig) (Provider, error) {
	"cloudflare": func(cfg config.ProviderConfig) (Provider, error) {
		token, ok := cfg.Auth["api_token"]
		if !ok || token == "" {
			return nil, fmt.Errorf("cloudflare api_token 未配置")
		}
		return NewCloudflareClient(token), nil
	},
	"tencent": func(cfg config.ProviderConfig) (Provider, error)  {
		id, ok1 := cfg.Auth["secret_id"]
		key, ok2 := cfg.Auth["secret_key"]
		if !ok1 || !ok2 || id == "" || key == "" {
            return nil, fmt.Errorf("tencent secret_id 或 secret_key 未配置")
		}
		return NewTencentClient(id, key), nil
	},
}

// newProviderClient 根据厂商名字创建对应客户端
func newProviderClient(name string, cfg config.ProviderConfig) (Provider, error) {
	if factory, ok := providerFactories[name]; ok {
		return factory(cfg)
	}
	// 可选：打印日志或报错
    return nil, fmt.Errorf("不支持的DNS厂商 %s", name)
}