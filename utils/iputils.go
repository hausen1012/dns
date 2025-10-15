package utils

import (
    "fmt"
    "io"
    "net"
    "net/http"
    "strings"
)

func GetPublicIP(url string) string {
    resp, err := http.Get(url)
    if err != nil {
        fmt.Println("获取公网 IP 失败:", err)
        return ""
    }
    defer resp.Body.Close()
    body, _ := io.ReadAll(resp.Body)
    return strings.TrimSpace(string(body))
}

func IsIPv4(ip string) bool {
    return net.ParseIP(ip) != nil && strings.Contains(ip, ".")
}

func IsIPv6(ip string) bool {
    return net.ParseIP(ip) != nil && strings.Contains(ip, ":")
}
