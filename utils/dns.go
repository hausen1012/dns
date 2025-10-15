package utils

import (
    "net"
    "strings"
    "errors"
)

// GuessRecordType 根据目标值判断 DNS 记录类型
func GuessRecordType(target string) string {
    ip := net.ParseIP(target)
    if ip != nil {
        if ip.To4() != nil {
            return "A"
        } else {
            return "AAAA"
        }
    }

    // 简单判断是不是域名（包含点，非 IP）
    if strings.Contains(target, ".") {
        return "CNAME"
    }

    // 其他情况默认 TXT
    return "TXT"
}

func SplitDomain(domain string) (subdomain string, rootDomain string, err error) {
    parts := strings.Split(domain, ".")
    l := len(parts)
    if l < 2 {
        return "", "", errors.New("域名格式错误")
    }

    rootDomain = parts[l-2] + "." + parts[l-1]

    if l == 2 {
        subdomain = "@"
    } else {
        subdomain = strings.Join(parts[:l-2], ".")
    }

    return subdomain, rootDomain, nil
}