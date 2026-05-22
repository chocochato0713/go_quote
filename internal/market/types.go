package market

import (
	"fmt"
	"strconv"
	"time"
)

// Quote 实时行情
type Quote struct {
	Code         string  `json:"code"`          // 股票代码
	Name         string  `json:"name"`          // 股票名称
	CurrentPrice float64 `json:"current_price"` // 当前价
	OpenPrice    float64 `json:"open_price"`    // 开盘价
	PrevClose    float64 `json:"prev_close"`    // 昨收价
	HighPrice    float64 `json:"high_price"`    // 最高价
	LowPrice     float64 `json:"low_price"`     // 最低价
	Volume       int64   `json:"volume"`        // 成交量(股)
	Amount       float64 `json:"amount"`        // 成交额
	Change       float64 `json:"change"`        // 涨跌额
	ChangePct    float64 `json:"change_pct"`    // 涨跌幅(%)
	Time         string  `json:"time"`          // 行情时间
	Market       string  `json:"market"`        // 市场: a/hk/us
}

// KLine K线数据
type KLine struct {
	Date   string  `json:"date"`   // 日期
	Open   float64 `json:"open"`   // 开盘价
	Close  float64 `json:"close"`  // 收盘价
	High   float64 `json:"high"`   // 最高价
	Low    float64 `json:"low"`    // 最低价
	Volume int64   `json:"volume"` // 成交量
}

// KLineType K线类型
type KLineType string

const (
	KLineDaily   KLineType = "daily"
	KLineWeekly  KLineType = "weekly"
	KLineMonthly KLineType = "monthly"
)

// Sector 板块行情
type Sector struct {
	Code      string  `json:"code"`       // 板块代码
	Name      string  `json:"name"`       // 板块名称
	ChangePct float64 `json:"change_pct"` // 涨跌幅
	LeadStock string  `json:"lead_stock"` // 领涨股
	Volume    int64   `json:"volume"`     // 成交量
	Amount    float64 `json:"amount"`     // 成交额
}

// SectorType 板块类型
type SectorType string

const (
	SectorIndustry SectorType = "industry" // 行业板块
	SectorConcept  SectorType = "concept"  // 概念板块
)

// RankItem 排行项
type RankItem struct {
	Code      string  `json:"code"`       // 股票代码
	Name      string  `json:"name"`       // 股票名称
	Price     float64 `json:"price"`      // 当前价
	ChangePct float64 `json:"change_pct"` // 涨跌幅
	Volume    int64   `json:"volume"`     // 成交量
	Amount    float64 `json:"amount"`     // 成交额
	Turnover  float64 `json:"turnover"`   // 换手率
}

// RankType 排行类型
type RankType string

const (
	RankRise     RankType = "rise"     // 涨幅排行
	RankFall     RankType = "fall"     // 跌幅排行
	RankVolume   RankType = "volume"   // 成交量排行
	RankTurnover RankType = "turnover" // 换手率排行
)

// DataSource 数据源接口
type DataSource interface {
	Name() string
	GetQuotes(codes []string) ([]Quote, error)
	GetKLine(code string, klineType KLineType, count int) ([]KLine, error)
	GetSectors(sectorType SectorType) ([]Sector, error)
	GetRank(market string, rankType RankType, count int) ([]RankItem, error)
}

// DetectMarket 根据股票代码判断市场
func DetectMarket(code string) string {
	if len(code) == 0 {
		return "a"
	}
	// 港股: hk开头或5位数字
	if len(code) >= 2 && (code[:2] == "hk" || code[:2] == "HK") {
		return "hk"
	}
	// 美股: us开头
	if len(code) >= 2 && (code[:2] == "us" || code[:2] == "US") {
		return "us"
	}
	// A股: sh/sz开头
	if len(code) >= 2 && (code[:2] == "sh" || code[:2] == "sz" ||
		code[:2] == "SH" || code[:2] == "SZ") {
		return "a"
	}
	return "a"
}

// FormatVolume 格式化成交量
func FormatVolume(vol int64) string {
	if vol >= 100000000 {
		return formatFloat(float64(vol)/100000000, 2) + "亿"
	}
	if vol >= 10000 {
		return formatFloat(float64(vol)/10000, 2) + "万"
	}
	return formatInt(vol)
}

// FormatAmount 格式化成交额
func FormatAmount(amt float64) string {
	if amt >= 100000000 {
		return formatFloat(amt/100000000, 2) + "亿"
	}
	if amt >= 10000 {
		return formatFloat(amt/10000, 2) + "万"
	}
	return formatFloat(amt, 2)
}

// FormatTime 格式化时间
func FormatTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func formatFloat(f float64, prec int) string {
	return fmt.Sprintf("%."+strconv.Itoa(prec)+"f", f)
}

func formatInt(i int64) string {
	return strconv.FormatInt(i, 10)
}

// jsonStr 从 map[string]interface{} 中获取字符串值，兼容字符串和数字类型
func jsonStr(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// jsonFloat 从 map[string]interface{} 中获取浮点值，兼容字符串和数字类型
func jsonFloat(m map[string]interface{}, key string) float64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return val
	case string:
		f, _ := strconv.ParseFloat(val, 64)
		return f
	default:
		return 0
	}
}

// jsonInt 从 map[string]interface{} 中获取整数值，兼容字符串和数字类型
func jsonInt(m map[string]interface{}, key string) int64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return int64(val)
	case string:
		i, _ := strconv.ParseInt(val, 10, 64)
		return i
	default:
		return 0
	}
}
