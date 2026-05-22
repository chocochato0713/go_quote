package market

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// TencentSource 腾讯财经数据源
type TencentSource struct {
	client *http.Client
}

func NewTencentSource() *TencentSource {
	return &TencentSource{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (t *TencentSource) Name() string {
	return "tencent"
}

// GetQuotes 获取实时行情
func (t *TencentSource) GetQuotes(codes []string) ([]Quote, error) {
	if len(codes) == 0 {
		return nil, fmt.Errorf("股票代码不能为空")
	}

	// 转换代码格式
	var tencentCodes []string
	for _, code := range codes {
		tencentCodes = append(tencentCodes, toTencentCode(code))
	}

	url := "http://qt.gtimg.cn/q=" + strings.Join(tencentCodes, ",")
	body, err := t.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("腾讯行情请求失败: %w", err)
	}

	var quotes []Quote
	lines := strings.Split(string(body), ";")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 格式: v_sh600000="1~浦发银行~600000~8.15~..."
		eqIdx := strings.Index(line, "=\"")
		if eqIdx < 0 {
			continue
		}
		varName := line[:eqIdx]
		valStart := eqIdx + 2
		valEnd := strings.LastIndex(line, "\"")
		if valEnd <= valStart {
			continue
		}

		value := line[valStart:valEnd]
		fields := strings.Split(value, "~")
		if len(fields) < 48 {
			continue
		}

		market := fields[0]
		name := fields[1]
		code := fields[2]
		currentPrice, _ := strconv.ParseFloat(fields[3], 64)
		prevClose, _ := strconv.ParseFloat(fields[4], 64)
		openPrice, _ := strconv.ParseFloat(fields[5], 64)
		volume, _ := strconv.ParseInt(fields[6], 10, 64) // 成交量(手) -> 需*100
		vol := volume * 100
		outerVol, _ := strconv.ParseInt(fields[7], 10, 64) // 外盘
		_ = outerVol
		highPrice, _ := strconv.ParseFloat(fields[33], 64)
		lowPrice, _ := strconv.ParseFloat(fields[34], 64)
		amount, _ := strconv.ParseFloat(fields[37], 64)
		changePct, _ := strconv.ParseFloat(fields[32], 64)
		change, _ := strconv.ParseFloat(fields[31], 64)
		timeStr := fields[30]

		// 还原原始代码前缀
		origCode := fromTencentCode(varName, code)

		marketLabel := "a"
		if market == "2" {
			marketLabel = "hk"
		} else if market == "3" {
			marketLabel = "us"
		}

		quotes = append(quotes, Quote{
			Code:         origCode,
			Name:         name,
			CurrentPrice: currentPrice,
			OpenPrice:    openPrice,
			PrevClose:    prevClose,
			HighPrice:    highPrice,
			LowPrice:     lowPrice,
			Volume:       vol,
			Amount:       amount,
			Change:       change,
			ChangePct:    changePct,
			Time:         timeStr,
			Market:       marketLabel,
		})
	}

	return quotes, nil
}

// GetKLine 获取K线数据
func (t *TencentSource) GetKLine(code string, klineType KLineType, count int) ([]KLine, error) {
	if count <= 0 {
		count = 20
	}

	// K线类型映射
	klineTypeStr := "day"
	switch klineType {
	case KLineWeekly:
		klineTypeStr = "week"
	case KLineMonthly:
		klineTypeStr = "month"
	}

	tencentCode := toTencentCode(code)
	// 腾讯K线接口: param=sh600000,day,,,100,qfq
	url := fmt.Sprintf(
		"http://web.ifzq.gtimg.cn/appstock/app/fqkline/get?param=%s,%s,,,%d,qfq",
		tencentCode, klineTypeStr, count,
	)

	body, err := t.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("腾讯K线请求失败: %w", err)
	}

	// 解析JSON响应
	var resp struct {
		Data struct {
			StockCode string `json:"code"`
			Day       [][]interface{} `json:"day,omitempty"`
			Week      [][]interface{} `json:"week,omitempty"`
			Month     [][]interface{} `json:"month,omitempty"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("腾讯K线解析失败: %w", err)
	}

	var rawData [][]interface{}
	switch klineType {
	case KLineWeekly:
		rawData = resp.Data.Week
	case KLineMonthly:
		rawData = resp.Data.Month
	default:
		rawData = resp.Data.Day
	}

	var klines []KLine
	for _, item := range rawData {
		if len(item) < 6 {
			continue
		}
		date, _ := item[0].(string)
		open, _ := parseFloat(item[1])
		close_, _ := parseFloat(item[2])
		high, _ := parseFloat(item[3])
		low, _ := parseFloat(item[4])
		vol, _ := parseFloat(item[5])

		klines = append(klines, KLine{
			Date:   date,
			Open:   open,
			Close:  close_,
			High:   high,
			Low:    low,
			Volume: int64(vol),
		})
	}

	return klines, nil
}

// GetSectors 获取板块行情
func (t *TencentSource) GetSectors(sectorType SectorType) ([]Sector, error) {
	// 腾讯板块接口
	var sectorCodes []string
	switch sectorType {
	case SectorConcept:
		// 概念板块
		sectorCodes = []string{
			"bk0428", "bk0429", "bk0430", "bk0431", "bk0432",
			"bk0433", "bk0434", "bk0435", "bk0436", "bk0437",
		}
	default:
		// 行业板块
		sectorCodes = []string{
			"bk0473", "bk0474", "bk0475", "bk0476", "bk0477",
			"bk0478", "bk0479", "bk0480", "bk0481", "bk0482",
			"bk0483", "bk0484", "bk0485", "bk0486", "bk0487",
			"bk0488", "bk0489", "bk0490", "bk0491", "bk0492",
		}
	}

	url := "http://qt.gtimg.cn/q=" + strings.Join(sectorCodes, ",")
	body, err := t.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("腾讯板块请求失败: %w", err)
	}

	var sectors []Sector
	lines := strings.Split(string(body), ";")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		eqIdx := strings.Index(line, "=\"")
		if eqIdx < 0 {
			continue
		}
		valStart := eqIdx + 2
		valEnd := strings.LastIndex(line, "\"")
		if valEnd <= valStart {
			continue
		}

		value := line[valStart:valEnd]
		fields := strings.Split(value, "~")
		if len(fields) < 48 {
			continue
		}

		// 板块代码从var名提取
		varCode := line[:eqIdx]
		sectorCode := strings.TrimPrefix(varCode, "v_")

		name := fields[1]
		changePct, _ := strconv.ParseFloat(fields[32], 64)
		vol, _ := strconv.ParseInt(fields[6], 10, 64)
		amt, _ := strconv.ParseFloat(fields[37], 64)

		sectors = append(sectors, Sector{
			Code:      sectorCode,
			Name:      name,
			ChangePct: changePct,
			Volume:    vol * 100,
			Amount:    amt,
		})
	}

	return sectors, nil
}

// GetRank 获取排行榜
func (t *TencentSource) GetRank(market string, rankType RankType, count int) ([]RankItem, error) {
	if count <= 0 {
		count = 10
	}

	// 腾讯排行接口
	sortField := "changepercent"
	asc := "0"
	switch rankType {
	case RankFall:
		sortField = "changepercent"
		asc = "1"
	case RankVolume:
		sortField = "volume"
	case RankTurnover:
		sortField = "turnoverratio"
	}

	node := "hs_a"
	if market == "sz" {
		node = "sa_a"
	}

	url := fmt.Sprintf(
		"http://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=1&num=%d&sort=%s&asc=%s&node=%s&symbol=&_s_r_a=init",
		count, sortField, asc, node,
	)

	body, err := t.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("腾讯排行请求失败: %w", err)
	}

	var rawItems []map[string]interface{}
	if err := json.Unmarshal(body, &rawItems); err != nil {
		return nil, fmt.Errorf("腾讯排行解析失败: %w", err)
	}

	var items []RankItem
	for _, item := range rawItems {
		items = append(items, RankItem{
			Code:      jsonStr(item, "code"),
			Name:      jsonStr(item, "name"),
			Price:     jsonFloat(item, "trade"),
			ChangePct: jsonFloat(item, "changepercent"),
			Volume:    jsonInt(item, "volume"),
			Amount:    jsonFloat(item, "amount"),
			Turnover:  jsonFloat(item, "turnoverratio"),
		})
	}

	return items, nil
}

// toTencentCode 将标准代码转为腾讯格式
func toTencentCode(code string) string {
	// sh600000 -> sh600000 (A股不变)
	// hk00700 -> hk00700
	// usAAPL -> usAAPL
	return code
}

// fromTencentCode 从腾讯var名还原原始代码
func fromTencentCode(varName, code string) string {
	// v_sh600000 -> sh600000
	prefix := strings.TrimPrefix(varName, "v_")
	if len(prefix) > 2 {
		return prefix[:2] + code
	}
	return code
}

func (t *TencentSource) httpGet(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Referer", "http://gu.qq.com")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP状态码: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

func parseFloat(v interface{}) (float64, error) {
	switch val := v.(type) {
	case string:
		return strconv.ParseFloat(val, 64)
	case float64:
		return val, nil
	case json.Number:
		return val.Float64()
	default:
		return 0, fmt.Errorf("无法解析: %v", v)
	}
}
