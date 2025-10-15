package provider

import (
    "context"
    "fmt"
    "strconv"
    "errors"
    "strings"

    "dns/models"
    "dns/utils"

    "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common"
	"github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common/profile"
	dnspod "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dnspod/v20210323"
)

type TencentClient struct {
    client *dnspod.Client
    ctx    context.Context
}

// 初始化
func NewTencentClient(secretId, secretKey string) *TencentClient {
    credential := common.NewCredential(
        secretId,
        secretKey,
    )
    cpf := profile.NewClientProfile()
    cpf.HttpProfile.Endpoint = "dnspod.ap-guangzhou.tencentcloudapi.com"
    client, _ := dnspod.NewClient(credential, "", cpf)
	return &TencentClient{
        client: client,
        ctx:    context.Background(),
    }
}

func (c *TencentClient) Create(domain, target, recordType string, ttl int) error {
    // 添加记录 https://github1s.com/TencentCloud/tencentcloud-sdk-go/blob/master/tencentcloud/dnspod/v20210323/client.go#L1213-L1214
    subdomain, rootDomain, err := utils.SplitDomain(domain)
    if err != nil {
        return err
    }

    record, err := c.Query(domain)
	if err != nil {
		return err
	}

    if record != nil {
		return fmt.Errorf("域名 %s 存在DNS记录", domain)
	}

    request := dnspod.NewCreateRecordRequest()
    request.Domain = common.StringPtr(rootDomain)
    request.SubDomain = common.StringPtr(subdomain)
    request.RecordType = common.StringPtr(recordType)
    request.RecordLine = common.StringPtr("默认") 
    request.Value = common.StringPtr(target)
    request.TTL = common.Uint64Ptr(uint64(ttl))

    _, err = c.client.CreateRecord(request)
    if err != nil {
        return err
    }

    return nil
}

func (c *TencentClient) Update(domain, target, recordType string, ttl int) error {

    subdomain, rootDomain, err := utils.SplitDomain(domain)
    if err != nil {
        return err
    }

    record, err := c.Query(domain)
	if err != nil {
		return err
	}

    if record == nil {
		return fmt.Errorf("域名 %s 没有DNS解析记录", domain)
	}

    request := dnspod.NewModifyRecordRequest()
    rercordId, err := strconv.ParseUint(record.ID, 10, 64)
    if err != nil {
        return errors.New("DNS记录ID转换异常")
    }
    request.RecordId = common.Uint64Ptr(rercordId)
    request.Domain = common.StringPtr(rootDomain)
    request.SubDomain = common.StringPtr(subdomain)
    request.RecordType = common.StringPtr(recordType)
    request.RecordLine = common.StringPtr("默认") 
    request.Value = common.StringPtr(target)
    request.TTL = common.Uint64Ptr(uint64(ttl))

    _, err = c.client.ModifyRecord(request)
    if err != nil {
        return err
    }
    return nil
}

func (c *TencentClient) Delete(domain string) error {

    _, rootDomain, err := utils.SplitDomain(domain)
    if err != nil {
        return err
    }

    record, err := c.Query(domain)
	if err != nil {
		return err
	}

    if record == nil {
		return fmt.Errorf("未找到域名 %s 的DNS记录", domain)
	}

    request := dnspod.NewDeleteRecordRequest()
    id, err := strconv.ParseUint(record.ID, 10, 64)
    if err != nil {
        return errors.New("DNS记录ID转换异常")
    }
    request.Domain = common.StringPtr(rootDomain)
    request.RecordId = common.Uint64Ptr(id)
    _, err = c.client.DeleteRecord(request)
    if err != nil {
		return err
	}

    return nil
}

func (c *TencentClient) Query(domain string) (*models.DNSRecord, error) {
    
    _, rootDomain, err := utils.SplitDomain(domain)
    if err != nil {
        return nil, err
    }

    records, err := c.GetDomainRecords(rootDomain)
    if err != nil {
        return nil, err
    }

    // Name 为全路径
    for _, r := range records {
        if r.Name == domain {
            return r, nil
        }
    }
    
    return nil, nil
}


func (c *TencentClient) QueryAll(domain string) ([]*models.DomainDNSRecords, error) {
    var allDomainRecords []*models.DomainDNSRecords

    // 获取所有域名
    allDomains, err := c.GetAllDomain()
    if err != nil {
        return nil, fmt.Errorf("获取域名列表失败")
    }
    if len(allDomains) == 0 {
        return nil, fmt.Errorf("账号下没有域名")
    }

    // 定义一个获取记录的内部函数，避免重复
    fetchRecords := func(d string) (*models.DomainDNSRecords, error) {
        records, err := c.GetDomainRecords(d)
        if err != nil {
            return nil, fmt.Errorf("获取域名 %s 的DNS记录失败", d)
        }
        if len(records) == 0 {
            return nil, fmt.Errorf("域名 %s 没有DNS记录", d)
        }
        return &models.DomainDNSRecords{
            Domain:  d,
            Records: records,
        }, nil
    }

    // 如果指定了 domain，只查这个域名
    if domain != "" {
        for _, d := range allDomains {
            if strings.HasSuffix(domain, d) {
                domainRecords, err := fetchRecords(domain)
                if err != nil {
                    return nil, err
                }
                return []*models.DomainDNSRecords{domainRecords}, nil
            }
        }
        return nil, fmt.Errorf("无法查询域名 %s 的DNS记录", domain)
    }

    // 没有指定 domain，则查所有域名
    for _, d := range allDomains {
        domainRecords, err := fetchRecords(d)
        if err != nil {
            fmt.Printf("%v\n", err) // 打印错误但继续
            continue
        }
        allDomainRecords = append(allDomainRecords, domainRecords)
    }

    return allDomainRecords, nil
}


// 获取账号下所有域名
func (c *TencentClient) GetAllDomain() ([]string, error) {
    var allDomains []string
    offset := int64(0)
    limit := int64(50)

    for {
        req := dnspod.NewDescribeDomainListRequest()
        domainType := "ALL"
        req.Type = &domainType
        req.Offset = &offset
        req.Limit = &limit

        resp, err := c.client.DescribeDomainList(req)
        if err != nil {
            return nil, err
        }
        domains := resp.Response.DomainList
        if len(domains) == 0 {
            break
        }

        for _, d := range domains {
            if *d.DNSStatus == "DNSERROR" {
                continue
            }
            allDomains = append(allDomains, *d.Name)
        }

        if int64(len(domains)) < limit {
            break
        }

        offset += limit
    }

    return allDomains, nil
}

// 获取域名的所有解析记录
func (c *TencentClient) GetDomainRecords(domain string) ([]*models.DNSRecord, error) {
    var allRecords []*models.DNSRecord
    offset := uint64(0)
    limit := uint64(50)

    for {
        req := dnspod.NewDescribeRecordListRequest()
        req.Domain = common.StringPtr(domain)
        req.Offset = common.Uint64Ptr(offset)
        req.Limit = common.Uint64Ptr(limit)

        resp, err := c.client.DescribeRecordList(req)
        if err != nil {
            return nil, err
        }

        records := resp.Response.RecordList
        // 没有查询到数据说明是最后一页
        if len(records) == 0 {
            break
        }

        // 转换数据
        for _, r := range records {
            if(*r.Type == "NS"){
                continue
            }
            fullName := domain
            if *r.Name != "@" && *r.Name != "" {
                fullName = *r.Name + "." + domain
            }
            rec := &models.DNSRecord{
                ID:      strconv.FormatUint(*r.RecordId, 10),
                Name:    fullName,
                Type:    *r.Type,
                Value:   *r.Value,
                TTL:     int(*r.TTL),
            }
            allRecords = append(allRecords, rec)
        }

        // 说明已经是最后一页
        if uint64(len(records)) < limit {
            break
        }

        offset += limit
    }

    return allRecords, nil
}
