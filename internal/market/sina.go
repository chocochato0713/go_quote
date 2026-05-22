package market

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// SinaSource 新浪财经数据源
type SinaSource struct {
	client *http.Client
}

func NewSinaSource() *SinaSource {
	return &SinaSource{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *SinaSource) Name() string {
	return "sina"
}

// GetQuotes 获取实时行情
func (s *SinaSource) GetQuotes(codes []string) ([]Quote, error) {
	if len(codes) == 0 {
		return nil, fmt.Errorf("股票代码不能为空")
	}

	// 按市场分组
	var aCodes, hkCodes, usCodes []string
	for _, code := range codes {
		market := DetectMarket(code)
		switch market {
		case "hk":
			hkCodes = append(hkCodes, code)
		case "us":
			usCodes = append(usCodes, code)
		default:
			aCodes = append(aCodes, code)
		}
	}

	var quotes []Quote

	if len(aCodes) > 0 {
		q, err := s.getAQuotes(aCodes)
		if err != nil {
			return nil, err
		}
		quotes = append(quotes, q...)
	}

	if len(hkCodes) > 0 {
		q, err := s.getHKQuotes(hkCodes)
		if err != nil {
			return nil, err
		}
		quotes = append(quotes, q...)
	}

	if len(usCodes) > 0 {
		q, err := s.getUSQuotes(usCodes)
		if err != nil {
			return nil, err
		}
		quotes = append(quotes, q...)
	}

	return quotes, nil
}

// getAQuotes 获取A股实时行情
func (s *SinaSource) getAQuotes(codes []string) ([]Quote, error) {
	url := "http://hq.sinajs.cn/list=" + strings.Join(codes, ",")
	body, err := s.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("新浪A股行情请求失败: %w", err)
	}

	var quotes []Quote
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		re := regexp.MustCompile(`var hq_str_(\w+)="(.*)"`)
		matches := re.FindStringSubmatch(line)
		if len(matches) < 3 || matches[2] == "" {
			continue
		}

		code := matches[1]
		fields := strings.Split(matches[2], ",")
		if len(fields) < 32 {
			continue
		}

		name := fields[0]
		openPrice, _ := strconv.ParseFloat(fields[1], 64)
		prevClose, _ := strconv.ParseFloat(fields[2], 64)
		currentPrice, _ := strconv.ParseFloat(fields[3], 64)
		highPrice, _ := strconv.ParseFloat(fields[4], 64)
		lowPrice, _ := strconv.ParseFloat(fields[5], 64)
		volume, _ := strconv.ParseInt(fields[8], 10, 64)
		amount, _ := strconv.ParseFloat(fields[9], 64)

		change := currentPrice - prevClose
		var changePct float64
		if prevClose > 0 {
			changePct = change / prevClose * 100
		}

		timeStr := fields[30] + " " + fields[31]

		quotes = append(quotes, Quote{
			Code:         code,
			Name:         name,
			CurrentPrice: currentPrice,
			OpenPrice:    openPrice,
			PrevClose:    prevClose,
			HighPrice:    highPrice,
			LowPrice:     lowPrice,
			Volume:       volume,
			Amount:       amount,
			Change:       change,
			ChangePct:    changePct,
			Time:         timeStr,
			Market:       "a",
		})
	}

	return quotes, nil
}

// getHKQuotes 获取港股实时行情
func (s *SinaSource) getHKQuotes(codes []string) ([]Quote, error) {
	var sinaCodes []string
	for _, code := range codes {
		// hk00700 -> rt_hk00700
		cleanCode := strings.TrimPrefix(code, "hk")
		sinaCodes = append(sinaCodes, "rt_hk"+cleanCode)
	}

	url := "http://hq.sinajs.cn/list=" + strings.Join(sinaCodes, ",")
	body, err := s.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("新浪港股行情请求失败: %w", err)
	}

	var quotes []Quote
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		re := regexp.MustCompile(`var hq_str_rt_hk(\d+)="(.*)"`)
		matches := re.FindStringSubmatch(line)
		if len(matches) < 3 || matches[2] == "" {
			continue
		}

		code := "hk" + matches[1]
		fields := strings.Split(matches[2], ",")
		if len(fields) < 13 {
			continue
		}

		name := fields[1]
		openPrice, _ := strconv.ParseFloat(fields[2], 64)
		prevClose, _ := strconv.ParseFloat(fields[3], 64)
		highPrice, _ := strconv.ParseFloat(fields[4], 64)
		lowPrice, _ := strconv.ParseFloat(fields[5], 64)
		currentPrice, _ := strconv.ParseFloat(fields[6], 64)
		volume, _ := strconv.ParseInt(fields[12], 10, 64)
		amount, _ := strconv.ParseFloat(fields[11], 64)

		change := currentPrice - prevClose
		var changePct float64
		if prevClose > 0 {
			changePct = change / prevClose * 100
		}

		quotes = append(quotes, Quote{
			Code:         code,
			Name:         name,
			CurrentPrice: currentPrice,
			OpenPrice:    openPrice,
			PrevClose:    prevClose,
			HighPrice:    highPrice,
			LowPrice:     lowPrice,
			Volume:       volume,
			Amount:       amount,
			Change:       change,
			ChangePct:    changePct,
			Time:         fields[17] + " " + fields[18],
			Market:       "hk",
		})
	}

	return quotes, nil
}

// getUSQuotes 获取美股实时行情
func (s *SinaSource) getUSQuotes(codes []string) ([]Quote, error) {
	var sinaCodes []string
	for _, code := range codes {
		// usAAPL -> gb_$aapl
		cleanCode := strings.TrimPrefix(code, "us")
		sinaCodes = append(sinaCodes, "gb_$"+strings.ToLower(cleanCode))
	}

	url := "http://hq.sinajs.cn/list=" + strings.Join(sinaCodes, ",")
	body, err := s.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("新浪美股行情请求失败: %w", err)
	}

	var quotes []Quote
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		re := regexp.MustCompile(`var hq_str_gb_\$(\w+)="(.*)"`)
		matches := re.FindStringSubmatch(line)
		if len(matches) < 3 || matches[2] == "" {
			continue
		}

		code := "us" + strings.ToUpper(matches[1])
		fields := strings.Split(matches[2], ",")
		if len(fields) < 8 {
			continue
		}

		name := fields[0]
		currentPrice, _ := strconv.ParseFloat(fields[1], 64)
		change, _ := strconv.ParseFloat(fields[2], 64)
		changePct, _ := strconv.ParseFloat(fields[3], 64)
		openPrice, _ := strconv.ParseFloat(fields[4], 64)
		highPrice, _ := strconv.ParseFloat(fields[5], 64)
		lowPrice, _ := strconv.ParseFloat(fields[6], 64)
		volume, _ := strconv.ParseInt(fields[10], 10, 64)
		prevClose := currentPrice - change

		quotes = append(quotes, Quote{
			Code:         code,
			Name:         name,
			CurrentPrice: currentPrice,
			OpenPrice:    openPrice,
			PrevClose:    prevClose,
			HighPrice:    highPrice,
			LowPrice:     lowPrice,
			Volume:       volume,
			Amount:       0,
			Change:       change,
			ChangePct:    changePct,
			Time:         fields[18],
			Market:       "us",
		})
	}

	return quotes, nil
}

// GetKLine 获取K线数据
func (s *SinaSource) GetKLine(code string, klineType KLineType, count int) ([]KLine, error) {
	if count <= 0 {
		count = 20
	}

	// scale映射: 240=日K, 1200=周K, 5200=月K
	scale := 240
	switch klineType {
	case KLineWeekly:
		scale = 1200
	case KLineMonthly:
		scale = 5200
	}

	url := fmt.Sprintf(
		"http://money.finance.sina.com.cn/quotes_service/api/json_v2.php/CN_MarketData.getKLineData?symbol=%s&scale=%d&ma=no&datalen=%d",
		code, scale, count,
	)

	body, err := s.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("新浪K线请求失败: %w", err)
	}

	// 解析JSON数组
	var rawItems []struct {
		Day    string `json:"day"`
		Open   string `json:"open"`
		High   string `json:"high"`
		Low    string `json:"low"`
		Close  string `json:"close"`
		Volume string `json:"volume"`
	}

	if err := json.Unmarshal(body, &rawItems); err != nil {
		return nil, fmt.Errorf("新浪K线解析失败: %w", err)
	}

	var klines []KLine
	for _, item := range rawItems {
		open, _ := strconv.ParseFloat(item.Open, 64)
		close_, _ := strconv.ParseFloat(item.Close, 64)
		high, _ := strconv.ParseFloat(item.High, 64)
		low, _ := strconv.ParseFloat(item.Low, 64)
		vol, _ := strconv.ParseInt(item.Volume, 10, 64)

		klines = append(klines, KLine{
			Date:   item.Day,
			Open:   open,
			Close:  close_,
			High:   high,
			Low:    low,
			Volume: vol,
		})
	}

	return klines, nil
}

// GetSectors 获取板块行情
func (s *SinaSource) GetSectors(sectorType SectorType) ([]Sector, error) {
	var url string
	switch sectorType {
	case SectorConcept:
		url = "http://vip.stock.finance.sina.com.cn/q/view/newSinaTh.php"
	default:
		url = "http://vip.stock.finance.sina.com.cn/q/view/newSinaHy.php"
	}

	body, err := s.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("新浪板块请求失败: %w", err)
	}

	// 新浪板块返回格式: var S_Finance_bankuai_sinaindustry = {"new_blhy":"new_blhy,玻璃行业,...",...}
	// 提取等号后面的JSON部分
	bodyStr := string(body)
	eqIdx := strings.Index(bodyStr, "=")
	if eqIdx < 0 {
		return nil, fmt.Errorf("新浪板块返回格式异常")
	}
	jsonStr := strings.TrimSpace(bodyStr[eqIdx+1:])
	// 去掉末尾分号
	jsonStr = strings.TrimSuffix(jsonStr, ";")

	var data map[string]string
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		return nil, fmt.Errorf("新浪板块JSON解析失败: %w", err)
	}

	var sectors []Sector
	for code, val := range data {
		fields := strings.Split(val, ",")
		if len(fields) < 10 {
			continue
		}

		name := fields[1]
		changePct, _ := strconv.ParseFloat(fields[3], 64)
		vol, _ := strconv.ParseInt(fields[6], 10, 64)
		amt, _ := strconv.ParseFloat(fields[7], 64)
		leadStock := fields[9]

		sectors = append(sectors, Sector{
			Code:      code,
			Name:      name,
			ChangePct: changePct,
			LeadStock: leadStock,
			Volume:    vol,
			Amount:    amt,
		})
	}

	return sectors, nil
}

// GetRank 获取排行榜
func (s *SinaSource) GetRank(market string, rankType RankType, count int) ([]RankItem, error) {
	if count <= 0 {
		count = 10
	}

	// 新浪排行API
	var url string
	switch market {
	case "sh":
		url = fmt.Sprintf("http://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=1&num=%d&sort=%s&asc=0&node=hs_a&symbol=&_s_r_a=init", count, rankSortField(rankType))
	case "sz":
		url = fmt.Sprintf("http://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=1&num=%d&sort=%s&asc=0&node=sa_a&symbol=&_s_r_a=init", count, rankSortField(rankType))
	default:
		url = fmt.Sprintf("http://vip.stock.finance.sina.com.cn/quotes_service/api/json_v2.php/Market_Center.getHQNodeData?page=1&num=%d&sort=%s&asc=0&node=hs_a&symbol=&_s_r_a=init", count, rankSortField(rankType))
	}

	if rankType == RankFall {
		url = strings.Replace(url, "asc=0", "asc=1", 1)
	}

	body, err := s.httpGet(url)
	if err != nil {
		return nil, fmt.Errorf("新浪排行请求失败: %w", err)
	}

	var rawItems []map[string]interface{}
	if err := json.Unmarshal(body, &rawItems); err != nil {
		return nil, fmt.Errorf("新浪排行解析失败: %w", err)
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

func rankSortField(rt RankType) string {
	switch rt {
	case RankRise, RankFall:
		return "changepercent"
	case RankVolume:
		return "volume"
	case RankTurnover:
		return "turnoverratio"
	default:
		return "changepercent"
	}
}

func (s *SinaSource) httpGet(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Referer", "http://finance.sina.com.cn")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP状态码: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}
