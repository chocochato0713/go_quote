# go_quote

金融行情数据获取工具，支持 A股、港股、美股全市场行情数据查询，多数据源容错，提供 Go SDK 和 CLI 两种使用方式。

## 项目结构

```
go_quote/
├── cmd/finclaw/main.go          # CLI 入口
├── internal/
│   ├── market/
│   │   ├── types.go             # 核心数据类型、DataSource 接口、辅助函数
│   │   ├── service.go           # MarketService 多数据源容错调度
│   │   ├── sina.go              # 新浪财经数据源（主源）
│   │   └── tencent.go           # 腾讯财经数据源（备用）
│   └── cli/
│       ├── root.go              # 根命令、颜色输出工具
│       ├── quote.go             # quote 子命令
│       ├── kline.go             # kline 子命令
│       ├── sector.go            # sector 子命令
│       └── rank.go              # rank 子命令
├── go.mod
└── go.sum
```

## 架构设计

### 分层架构

```
┌─────────────────────────────────────┐
│           CLI (cobra)               │   命令行入口层
│  quote / kline / sector / rank      │
├─────────────────────────────────────┤
│         MarketService               │   服务调度层
│   多数据源优先级遍历 + 容错切换      │
├──────────────┬──────────────────────┤
│  SinaSource  │   TencentSource      │   数据源层
│  (主源)       │   (备用)             │
├──────────────┴──────────────────────┤
│     DataSource Interface            │   接口抽象层
│  GetQuotes / GetKLine / GetSectors  │
│  / GetRank                          │
├─────────────────────────────────────┤
│     Types: Quote / KLine / Sector   │   数据模型层
│     / RankItem / KLineType / ...    │
└─────────────────────────────────────┘
```

### 核心设计原则

**1. 接口抽象（DataSource）**

所有数据源实现统一的 `DataSource` 接口，上层调用者无需关心底层是新浪还是腾讯：

```go
type DataSource interface {
    Name() string
    GetQuotes(codes []string) ([]Quote, error)
    GetKLine(code string, klineType KLineType, count int) ([]KLine, error)
    GetSectors(sectorType SectorType) ([]Sector, error)
    GetRank(market string, rankType RankType, count int) ([]RankItem, error)
}
```

**2. 多数据源容错（MarketService）**

`MarketService` 持有按优先级排列的数据源列表，请求时依次尝试：

- 新浪财经（主源）— 优先使用
- 腾讯财经（备用）— 主源失败时自动切换

容错逻辑：遍历数据源列表，首个返回有效数据的源即为结果；若当前源返回错误，打印日志并切换到下一源；所有源均失败则返回聚合错误。

**3. 市场自动识别**

通过股票代码前缀自动判断市场，无需手动指定：

| 前缀 | 市场 | 示例 |
|------|------|------|
| `sh` / `sz` | A股 | `sh600000`, `sz000001` |
| `hk` | 港股 | `hk00700`, `hk09988` |
| `us` | 美股 | `usAAPL`, `usTSLA` |

### 数据源 API 映射

| 功能 | 新浪财经 API | 腾讯财经 API |
|------|-------------|-------------|
| A股行情 | `hq.sinajs.cn/list=sh600000` | `qt.gtimg.cn/q=sh600000` |
| 港股行情 | `hq.sinajs.cn/list=rt_hk00700` | `qt.gtimg.cn/q=hk00700` |
| 美股行情 | `hq.sinajs.cn/list=gb_$aapl` | `qt.gtimg.cn/q=usAAPL` |
| K线 | `CN_MarketData.getKLineData` | `appstock/app/fqkline/get` |
| 板块 | `newSinaHy.php` / `newSinaTh.php` | `qt.gtimg.cn/q=bkXXXX` |
| 排行 | `Market_Center.getHQNodeData` | 同新浪（备用） |

## 数据类型

### Quote — 实时行情

```go
type Quote struct {
    Code         string  // 股票代码，如 sh600000
    Name         string  // 股票名称
    CurrentPrice float64 // 当前价
    OpenPrice    float64 // 开盘价
    PrevClose    float64 // 昨收价
    HighPrice    float64 // 最高价
    LowPrice     float64 // 最低价
    Volume       int64   // 成交量（股）
    Amount       float64 // 成交额
    Change       float64 // 涨跌额
    ChangePct    float64 // 涨跌幅（%）
    Time         string  // 行情时间
    Market       string  // 市场: "a" / "hk" / "us"
}
```

### KLine — K线数据

```go
type KLine struct {
    Date   string  // 日期
    Open   float64 // 开盘价
    Close  float64 // 收盘价
    High   float64 // 最高价
    Low    float64 // 最低价
    Volume int64   // 成交量
}
```

K线类型常量：`KLineDaily`（日K）、`KLineWeekly`（周K）、`KLineMonthly`（月K）

### Sector — 板块行情

```go
type Sector struct {
    Code      string  // 板块代码
    Name      string  // 板块名称
    ChangePct float64 // 涨跌幅
    LeadStock string  // 领涨股
    Volume    int64   // 成交量
    Amount    float64 // 成交额
}
```

板块类型常量：`SectorIndustry`（行业）、`SectorConcept`（概念）

### RankItem — 排行项

```go
type RankItem struct {
    Code      string  // 股票代码
    Name      string  // 股票名称
    Price     float64 // 当前价
    ChangePct float64 // 涨跌幅
    Volume    int64   // 成交量
    Amount    float64 // 成交额
    Turnover  float64 // 换手率
}
```

排行类型常量：`RankRise`（涨幅）、`RankFall`（跌幅）、`RankVolume`（成交量）、`RankTurnover`（换手率）

## CLI 使用

### 构建

```bash
go build -o go_quote ./cmd/finclaw/
```

### 命令总览

```
go_quote quote  <codes...>           查询实时行情
go_quote kline   <code>              查询K线数据
go_quote sector                     查询板块行情
go_quote rank                       查询排行榜
```

### quote — 实时行情

查询一只或多只股票的实时行情，支持跨市场混合查询：

```bash
# A股
go_quote quote sh600000

# 多只A股
go_quote quote sh600000 sz000001

# 跨市场
go_quote quote sh600000 hk00700 usAAPL
```

输出字段：代码、名称、当前价、涨跌额、涨跌幅、昨收、成交量、成交额、时间。涨红跌绿颜色标记。

### kline — K线数据

查询单只股票的K线数据：

```bash
# 日K线，默认20条
go_quote kline sh600000

# 周K线，30条
go_quote kline sh600000 -t weekly -n 30

# 月K线
go_quote kline sh600000 -t monthly
```

| 参数 | 简写 | 默认值 | 说明 |
|------|------|--------|------|
| `--type` | `-t` | `daily` | K线类型: `daily` / `weekly` / `monthly` |
| `--count` | `-n` | `20` | 返回K线条数 |

### sector — 板块行情

查询行业或概念板块：

```bash
# 行业板块（默认）
go_quote sector

# 概念板块
go_quote sector -t concept
```

| 参数 | 简写 | 默认值 | 说明 |
|------|------|--------|------|
| `--type` | `-t` | `industry` | 板块类型: `industry` / `concept` |

输出按涨跌幅降序排列。

### rank — 排行榜

查询涨幅、跌幅、成交量、换手率排行：

```bash
# 涨幅排行，沪市，前10名
go_quote rank

# 跌幅排行，深市，前20名
go_quote rank -t fall -m sz -n 20

# 成交量排行
go_quote rank -t volume

# 换手率排行
go_quote rank -t turnover
```

| 参数 | 简写 | 默认值 | 说明 |
|------|------|--------|------|
| `--type` | `-t` | `rise` | 排行类型: `rise` / `fall` / `volume` / `turnover` |
| `--market` | `-m` | `sh` | 市场: `sh`（沪市）/ `sz`（深市） |
| `--count` | `-n` | `10` | 返回排行数量 |

---

## Go SDK 使用（其他 Agent / 模块集成指南）

go_quote 的 `internal/market` 包可作为 Go SDK 被其他模块或 Agent 直接引用，无需通过 CLI。

### 快速集成

```go
package main

import (
    "fmt"
    "log"

    "go_quote/internal/market"
)

func main() {
    // 1. 创建行情服务实例（自动包含新浪+腾讯双数据源）
    svc := market.NewMarketService()

    // 2. 获取实时行情
    quotes, err := svc.GetQuotes([]string{"sh600000", "sz000001"})
    if err != nil {
        log.Fatal(err)
    }
    for _, q := range quotes {
        fmt.Printf("%s %s 当前价:%.2f 涨跌幅:%.2f%%\n",
            q.Code, q.Name, q.CurrentPrice, q.ChangePct)
    }

    // 3. 获取K线
    klines, err := svc.GetKLine("sh600000", market.KLineDaily, 10)
    if err != nil {
        log.Fatal(err)
    }
    for _, k := range klines {
        fmt.Printf("%s 开:%.2f 收:%.2f 高:%.2f 低:%.2f\n",
            k.Date, k.Open, k.Close, k.High, k.Low)
    }

    // 4. 获取板块行情
    sectors, err := svc.GetSectors(market.SectorIndustry)
    if err != nil {
        log.Fatal(err)
    }
    for _, s := range sectors {
        fmt.Printf("%s %s 涨跌幅:%.2f%%\n", s.Code, s.Name, s.ChangePct)
    }

    // 5. 获取排行榜
    items, err := svc.GetRank("sh", market.RankRise, 10)
    if err != nil {
        log.Fatal(err)
    }
    for i, item := range items {
        fmt.Printf("#%d %s %s %.2f %.2f%%\n",
            i+1, item.Code, item.Name, item.Price, item.ChangePct)
    }
}
```

### API 参考

#### `NewMarketService() *MarketService`

创建行情服务实例，默认包含新浪（主源）和腾讯（备用）两个数据源，支持自动容错切换。

#### `svc.GetQuotes(codes []string) ([]Quote, error)`

获取实时行情。`codes` 为股票代码切片，支持混合市场：

```go
// A股
quotes, _ := svc.GetQuotes([]string{"sh600000"})

// 港股
quotes, _ := svc.GetQuotes([]string{"hk00700"})

// 美股
quotes, _ := svc.GetQuotes([]string{"usAAPL"})

// 混合市场
quotes, _ := svc.GetQuotes([]string{"sh600000", "hk00700", "usAAPL"})
```

#### `svc.GetKLine(code string, klineType KLineType, count int) ([]KLine, error)`

获取K线数据：

```go
// 日K线，50条
klines, _ := svc.GetKLine("sh600000", market.KLineDaily, 50)

// 周K线
klines, _ := svc.GetKLine("sh600000", market.KLineWeekly, 20)

// 月K线
klines, _ := svc.GetKLine("sh600000", market.KLineMonthly, 12)
```

#### `svc.GetSectors(sectorType SectorType) ([]Sector, error)`

获取板块行情：

```go
// 行业板块
sectors, _ := svc.GetSectors(market.SectorIndustry)

// 概念板块
sectors, _ := svc.GetSectors(market.SectorConcept)
```

#### `svc.GetRank(market string, rankType RankType, count int) ([]RankItem, error)`

获取排行榜：

```go
// 沪市涨幅前20
items, _ := svc.GetRank("sh", market.RankRise, 20)

// 深市跌幅前10
items, _ := svc.GetRank("sz", market.RankFall, 10)

// 沪市成交量排行
items, _ := svc.GetRank("sh", market.RankVolume, 15)

// 沪市换手率排行
items, _ := svc.GetRank("sh", market.RankTurnover, 10)
```

`market` 参数：`"sh"`（沪市）、`"sz"`（深市）

### 自定义数据源

实现 `DataSource` 接口即可扩展新的数据源，并注册到 `MarketService`：

```go
type MySource struct{}

func (m *MySource) Name() string { return "my_source" }
func (m *MySource) GetQuotes(codes []string) ([]market.Quote, error) { /* ... */ }
func (m *MySource) GetKLine(code string, kt market.KLineType, n int) ([]market.KLine, error) { /* ... */ }
func (m *MySource) GetSectors(st market.SectorType) ([]market.Sector, error) { /* ... */ }
func (m *MySource) GetRank(market string, rt market.RankType, n int) ([]market.RankItem, error) { /* ... */ }
```

注册方式 — 修改 `NewMarketService` 或直接操作 `sources` 切片：

```go
svc := market.NewMarketService()
// MarketService.sources 当前为非导出字段，如需自定义数据源，
// 可在 internal/market/service.go 中调整 NewMarketService 的初始化逻辑，
// 或添加 WithSources 选项函数
```

### 辅助工具函数

```go
// 判断股票代码所属市场: "a" / "hk" / "us"
market.DetectMarket("sh600000")  // → "a"
market.DetectMarket("hk00700")   // → "hk"
market.DetectMarket("usAAPL")    // → "us"

// 格式化成交量（自动万/亿单位）
market.FormatVolume(751618000)   // → "7.52亿"
market.FormatVolume(54150000)    // → "5415.00万"

// 格式化成交额
market.FormatAmount(670000000)   // → "6.70亿"
market.FormatAmount(28540000)    // → "2854.00万"
```

### Agent 集成模式建议

**模式一：直接 SDK 调用**

适用于与 go_quote 在同一进程的 Agent，直接 import 包调用：

```go
import "go_quote/internal/market"

func HandleMarketQuery(query string) string {
    svc := market.NewMarketService()
    quotes, err := svc.GetQuotes(parseCodes(query))
    if err != nil {
        return fmt.Sprintf("行情查询失败: %v", err)
    }
    return formatQuotes(quotes)
}
```

**模式二：CLI 子进程调用**

适用于异构语言或隔离环境的 Agent，通过执行 CLI 命令获取数据：

```go
func QueryQuotes(codes []string) (string, error) {
    args := append([]string{"quote"}, codes...)
    out, err := exec.Command("./go_quote", args...).Output()
    return string(out), err
}
```

**模式三：HTTP 服务封装（推荐用于多 Agent 协作）**

将 go_quote 封装为 HTTP API 服务，供多个 Agent 通过网络调用：

```go
package main

import (
    "encoding/json"
    "net/http"
    "strings"

    "go_quote/internal/market"
)

var svc = market.NewMarketService()

func main() {
    http.HandleFunc("/api/quote", func(w http.ResponseWriter, r *http.Request) {
        codes := strings.Split(r.URL.Query().Get("codes"), ",")
        quotes, err := svc.GetQuotes(codes)
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        json.NewEncoder(w).Encode(quotes)
    })

    http.HandleFunc("/api/kline", func(w http.ResponseWriter, r *http.Request) {
        code := r.URL.Query().Get("code")
        klineType := market.KLineDaily
        count := 20
        klines, err := svc.GetKLine(code, klineType, count)
        if err != nil {
            http.Error(w, err.Error(), 500)
            return
        }
        json.NewEncoder(w).Encode(klines)
    })

    http.ListenAndServe(":8080", nil)
}
```

Agent 调用示例：
```
GET /api/quote?codes=sh600000,sz000001
GET /api/kline?code=sh600000&type=daily&count=20
```

### 注意事项

1. **数据源限制**：新浪和腾讯的免费 API 有频率限制，高频调用可能被限流，建议加入请求间隔或缓存
2. **交易时间**：实时行情仅在交易时段更新，非交易时段返回的是最近一次收盘数据
3. **成交量单位**：`Quote.Volume` 和 `KLine.Volume` 的单位是**股**，格式化函数会自动转换为万/亿
4. **港股代码格式**：使用 `hk` 前缀 + 5位数字，如 `hk00700`（腾讯控股）
5. **美股代码格式**：使用 `us` 前缀 + 股票符号，如 `usAAPL`（苹果）

## 依赖

- `github.com/spf13/cobra` — CLI 命令框架
- Go 标准库 — `net/http`、`encoding/json`、`strconv`、`regexp` 等

## 构建 & 运行

```bash
# 构建
go build -o go_quote ./cmd/finclaw/

# 查看帮助
./go_quote --help

# 查询行情
./go_quote quote sh600000

# 查询K线
./go_quote kline sh600000 -t daily -n 10

# 查询板块
./go_quote sector -t industry

# 查询排行
./go_quote rank -t rise -m sh -n 10
```
