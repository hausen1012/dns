package models

// 单个DNS解析记录
type DNSRecord struct {
    ID      string
    Name    string
    Type    string
    Value string
    TTL     int
}

// 域名下DNS解析记录列表
type DomainDNSRecords struct {
    Domain  string
    Records []*DNSRecord
}
