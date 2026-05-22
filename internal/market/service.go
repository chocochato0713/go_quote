package market

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

// MarketService 行情服务，支持多数据源容错
type MarketService struct {
	sources []DataSource
	client  *http.Client
}

func NewMarketService() *MarketService {
	return &MarketService{
		sources: []DataSource{
			NewSinaSource(),
			NewTencentSource(),
		},
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// GetQuotes 获取实时行情，多数据源容错
func (s *MarketService) GetQuotes(codes []string) ([]Quote, error) {
	var lastErr error
	for _, src := range s.sources {
		quotes, err := src.GetQuotes(codes)
		if err != nil {
			log.Printf("[行情] 数据源 %s 获取失败: %v, 尝试切换...", src.Name(), err)
			lastErr = err
			continue
		}
		if len(quotes) > 0 {
			return quotes, nil
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("所有数据源均获取失败，最后错误: %w", lastErr)
	}
	return nil, errors.New("所有数据源均返回空数据")
}

// GetKLine 获取K线数据，多数据源容错
func (s *MarketService) GetKLine(code string, klineType KLineType, count int) ([]KLine, error) {
	var lastErr error
	for _, src := range s.sources {
		klines, err := src.GetKLine(code, klineType, count)
		if err != nil {
			log.Printf("[K线] 数据源 %s 获取失败: %v, 尝试切换...", src.Name(), err)
			lastErr = err
			continue
		}
		if len(klines) > 0 {
			return klines, nil
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("所有数据源均获取失败，最后错误: %w", lastErr)
	}
	return nil, errors.New("所有数据源均返回空数据")
}

// GetSectors 获取板块行情，多数据源容错
func (s *MarketService) GetSectors(sectorType SectorType) ([]Sector, error) {
	var lastErr error
	for _, src := range s.sources {
		sectors, err := src.GetSectors(sectorType)
		if err != nil {
			log.Printf("[板块] 数据源 %s 获取失败: %v, 尝试切换...", src.Name(), err)
			lastErr = err
			continue
		}
		if len(sectors) > 0 {
			return sectors, nil
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("所有数据源均获取失败，最后错误: %w", lastErr)
	}
	return nil, errors.New("所有数据源均返回空数据")
}

// GetRank 获取排行榜，多数据源容错
func (s *MarketService) GetRank(market string, rankType RankType, count int) ([]RankItem, error) {
	var lastErr error
	for _, src := range s.sources {
		items, err := src.GetRank(market, rankType, count)
		if err != nil {
			log.Printf("[排行] 数据源 %s 获取失败: %v, 尝试切换...", src.Name(), err)
			lastErr = err
			continue
		}
		if len(items) > 0 {
			return items, nil
		}
	}
	if lastErr != nil {
		return nil, fmt.Errorf("所有数据源均获取失败，最后错误: %w", lastErr)
	}
	return nil, errors.New("所有数据源均返回空数据")
}
