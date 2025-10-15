package constants

// ANSI 颜色码
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
)

const (
    DefaultConfigPath = "conf/config.yaml"
    DefaultRecordType = "A"

    ActionCreate   = "create"
    ActionUpdate   = "update"
    ActionDelete   = "delete"
    ActionQuery    = "query"
    ActionQueryAll = "query_all"

    UsageMsg        = "用法: dns <action> [domain] [target] [recordType]"
    CreateMissingMsg = "创建记录失败: 缺少解析目标"

    FormatRecord   = "%s -> %s (Type: %s, TTL: %d)\n"
    FormatCreateOK = "创建记录成功: " + FormatRecord
    FormatUpdateOK = "更新记录成功: " + FormatRecord
    FormatDeleteOK = "删除记录成功: %s\n"
    FormatNotFound = "未找到域名 %s 的DNS记录"

    ErrCreate   = "创建记录失败"
    ErrUpdate   = "更新记录失败"
    ErrDelete   = "删除记录失败"
    ErrQuery    = "查询域名解析记录失败"
    ErrQueryAll = "查询域名所有解析记录失败"
)
