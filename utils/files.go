package utils

import (
    "encoding/json"
    "os"
    "path/filepath"
)

// LoadCache 读取 JSON 文件到 map
func LoadCache(path string) (map[string]string, error) {
    cache := make(map[string]string)
    data, err := os.ReadFile(path)
    if err != nil {
        return cache, err
    }
    if err := json.Unmarshal(data, &cache); err != nil {
        return cache, err
    }
    return cache, nil
}

// SaveCache 把 map 保存为 JSON 文件
func SaveCache(path string, cache map[string]string) error {
    data, err := json.MarshalIndent(cache, "", "  ")
    if err != nil {
        return err
    }
    if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
        return err
    }
    return os.WriteFile(path, data, 0644)
}
