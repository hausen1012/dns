package provider

import (
	"context"
	"fmt"
	"strings"
	"path/filepath"

	"dns/utils"
	"dns/models"

	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
	"github.com/cloudflare/cloudflare-go/v6/option"
	"github.com/cloudflare/cloudflare-go/v6/zones"
)

type CloudflareClient struct {
    client *cloudflare.Client
    ctx    context.Context
}

func NewCloudflareClient(token string) *CloudflareClient {
    client := cloudflare.NewClient(option.WithAPIToken(token))
    return &CloudflareClient{
        client: client,
        ctx:    context.Background(),
    }
}

// 创建记录
func (c *CloudflareClient) Create(domain, target, recordType string, ttl int) error {
	zoneID, err := c.getZoneID(domain)
	if err != nil {
		return err
	}

	// 根据 recordType 创建对应的 RecordParam
	var body dns.RecordNewParamsBodyUnion
	switch strings.ToUpper(recordType) {
	case "A":
		body = &dns.ARecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.ARecordType(recordType)),
		}
	case "AAAA":
		body = &dns.AAAARecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.AAAARecordType(recordType)),
		}
	case "CNAME":
		body = &dns.CNAMERecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.CNAMERecordType(recordType)),
		}
	case "TXT":
		body = &dns.TXTRecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.TXTRecordType(recordType)),
		}
	default:
		return fmt.Errorf("不支持的解析类型 %s", recordType)
	}

	_, err = c.client.DNS.Records.New(c.ctx, dns.RecordNewParams{
		ZoneID:  cloudflare.F(zoneID),
		Body:   body,
	})
	if err != nil {
		return err
	}

	return nil
}

// 更新记录
func (c *CloudflareClient) Update(domain, target, recordType string, ttl int) error {
	// 1. 查询记录，没有查询到则抛出异常
	record, err := c.Query(domain)
	if err != nil {
		return err
	}

	if record == nil {
		return fmt.Errorf("未找到域名 %s 的DNS记录", domain)
	}

	// 2. 执行更新操作
	zoneID, err := c.getZoneID(domain)
	if err != nil {
		return err
	}

	var body dns.RecordUpdateParamsBodyUnion
	switch strings.ToUpper(recordType) {
	case "A":
		body = &dns.ARecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.ARecordType(recordType)),
		}
	case "AAAA":
		body = &dns.AAAARecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.AAAARecordType(recordType)),
		}
	case "CNAME":
		body = &dns.CNAMERecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.CNAMERecordType(recordType)),
		}
	case "TXT":
		body = &dns.TXTRecordParam{
			Name:    cloudflare.F(domain),
			Content: cloudflare.F(target),
			TTL:     cloudflare.F(dns.TTL(ttl)),
			Type:    cloudflare.F(dns.TXTRecordType(recordType)),
		}
	default:
		return fmt.Errorf("不支持的解析类型 %s", recordType)
	}

	_, err = c.client.DNS.Records.Update(
		c.ctx, 
		record.ID,
		dns.RecordUpdateParams{
			ZoneID: cloudflare.F(zoneID),
			Body:   body,
		},
	)
	if err != nil {
		return err
	}
	return nil
}

// 删除记录
func (c *CloudflareClient) Delete(domain string) error {

	// 1. 查询记录，没有查询到则抛出异常
	record, err := c.Query(domain)
	if err != nil {
		return err
	}

	if record == nil {
		return fmt.Errorf("未找到域名 %s 的DNS记录", domain)
	}

	// 2. 执行删除操作
	zoneID, err := c.getZoneID(domain)
	if err != nil {
		return err
	}
	_, err = c.client.DNS.Records.Delete(
		c.ctx, 
		record.ID,
		dns.RecordDeleteParams{
			ZoneID: cloudflare.F(zoneID),
		},
	)
	if err != nil {
		return err
	}
	return nil
}

// 查询单个域名记录
func (c *CloudflareClient) Query(domain string) (*models.DNSRecord, error) {

	zoneID, err := c.getZoneID(domain)
	if err != nil {
		return nil, err
	}

	// func (r *RecordService) List(ctx context.Context, params RecordListParams, opts ...option.RequestOption) (res *pagination.V4PagePaginationArray[RecordResponse], err error) 
	resp, err := c.client.DNS.Records.List(c.ctx, dns.RecordListParams{
		ZoneID: cloudflare.F(zoneID),
		Name: cloudflare.F(dns.RecordListParamsName{
			Exact:      cloudflare.F(domain),
		}),
	})
	if err != nil {
		return nil, err
	}
	// resp 类型为 pagination.V4PagePaginationArray[dns.RecordResponse] => https://github1s.com/cloudflare/cloudflare-go/blob/main/packages/pagination/pagination.go#L187-L193
	// RecordResponse => https://github1s.com/cloudflare/cloudflare-go/blob/main/dns/record.go#L3269-L3321
    records := resp.Result
	if len(records) > 0 {
		record := records[0]
		dnsRecord := &models.DNSRecord{
			ID:		 record.ID,
			Name:    record.Name,
			Type:    string(record.Type),
			Value:   record.Content,
			TTL:     int(record.TTL),
		}
		return dnsRecord, nil
	}

    return nil, nil
}

func (c *CloudflareClient) QueryAll(domain string) ([]*models.DomainDNSRecords, error) {
    var allDomainRecords []*models.DomainDNSRecords

    // 获取所有 Zone 缓存
    cache, err := c.getZoneList()
    if err != nil {
        return nil, err
    }

    if domain != "" {
        // 尝试找到匹配的 zoneID
        var zoneID string
		var zoneDomain string
        for zoneName, id := range cache {
            if strings.HasSuffix(domain, zoneName) {
                zoneID = id
				zoneDomain = zoneName
                break
            }
        }

        if zoneID != "" {
            // 找到 zoneID，查询单个域名
            records, err := c.queryZoneRecords(zoneDomain, zoneID)
            if err != nil {
                return nil, err
            }
            allDomainRecords = append(allDomainRecords, records)
            return allDomainRecords, nil
        }
		return nil, fmt.Errorf("无法查询域名 %s 的DNS记录", domain)
    }

    // 查询所有域名
    for zoneDomain, zoneID := range cache {
        records, err := c.queryZoneRecords(zoneDomain, zoneID)
        if err != nil {
            return nil, err
        }
        allDomainRecords = append(allDomainRecords, records)
    }

    return allDomainRecords, nil
}


// 获取所有 Zone，返回 map[name]id
func (c *CloudflareClient) getZoneList() (map[string]string, error) {
    zoneCacheFile := filepath.Join("tmp", ".cf_zone_cache.json")

    // 1. 尝试从缓存读取
    cache, _ := utils.LoadCache(zoneCacheFile)
    if len(cache) > 0 {
        return cache, nil
    }

    // 2. 调用 Cloudflare API 获取 Zone 列表
    resp, err := c.client.Zones.List(c.ctx, zones.ZoneListParams{})
    if err != nil {
        return nil, fmt.Errorf("获取DNS区域列表失败: %w", err)
    }

    if len(resp.Result) == 0 {
        return nil, fmt.Errorf("未找到任何DNS区域")
    }

    // 3. 保存到缓存
    for _, zone := range resp.Result {
        cache[zone.Name] = zone.ID
    }
    _ = utils.SaveCache(zoneCacheFile, cache)

    return cache, nil
}

// 获取 ZoneID
func (c *CloudflareClient) getZoneID(domain string) (string, error) {
    cache, _ := c.getZoneList() // 使用 getZoneList 获取缓存或 API

    for zoneName, zoneID := range cache {
        if strings.HasSuffix(domain, zoneName) {
            return zoneID, nil
        }
    }

    return "", fmt.Errorf("未找到域名 %s 的DNS区域", domain)
}

// 单个 Zone 查询封装
func (c *CloudflareClient) queryZoneRecords(domain, zoneID string) (*models.DomainDNSRecords, error) {
    resp, err := c.client.DNS.Records.List(c.ctx, dns.RecordListParams{
		ZoneID: cloudflare.F(zoneID),
	})
    if err != nil {
        return nil, fmt.Errorf("查询域名 %s 的DNS记录失败: %w", domain, err)
    }

    var records []*models.DNSRecord
    for _, r := range resp.Result {
        records = append(records, &models.DNSRecord{
            Name:  r.Name,
            Type: string(r.Type),
            Value: r.Content,
            TTL:   int(r.TTL),
        })
    }

    return &models.DomainDNSRecords{
        Domain:  domain,
        Records: records,
    }, nil
}
