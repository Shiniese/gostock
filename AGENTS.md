# GoStock — AGENTS.md

GoStock 是一个 Go 二进制命令行工具，用于**增量抓取** A 股行情数据、**计算技术指标**、**条件选股**、**导出数据**以及**管理选股策略**。

## 工具链与常用命令

- Go 版本：1.26
- 构建：`go build .`（根目录 `main.go` → `cmd/` 包，cobra 官方风格）
- 测试：`go test ./...` —— **代码库已有 133 个测试（覆盖 db / crawler / indicators / service / expr / cmd 各层）**，修改后务必跑通全量测试。注意部分指标使用 `github.com/markcheno/go-talib`，测试期望值与标准 TA-Lib 一致（如 EMA 以 SMA 为种子而非 data[0]）。
- 运行：`./gostock --db ./gostock.db <子命令> ...`
- 校验：`go vet ./...`

## 近期变更

### 12. Cron 部署 + Agent 工具化改造（命令组重构）
- **命令重组**：顶层 `update`/`calc`/`screen` 命令已删除，迁移至两大命令组：
  - `sync` 组（cron/人类用，人类友好输出）：`sync daily`（一键每日：股票列表+K线+指标，内置当日幂等检查）、`sync update`（原 update，去掉 `--market`）、`sync calc`（原 calc）、`sync list-stocks`（原 `update --market` 拆出）
  - `query` 组（agent 用，默认 TOON，`--format json` 可切回）：`query stock <code>`（单股快照）、`query kline <code>`（历史序列，`--with-indicators`/`--fields`）、`query screen`（条件选股，`--filter`/`--sort-by`/`--limit`/`--with-name`）、`query info`（元信息，`--period` 可选）
- **`--quiet` 全局标志**（root）：静默模式，仅错误输出到 stderr，供 cron 使用；成功退出码 0，失败非零
- **query 输出约定**：stdout 只有 TOON（cobra `SilenceErrors/SilenceUsage` 已启用，错误时输出 `error: ...` 字段到 stdout 且退出码非零；`--format json` 时错误输出 `{"error": "..."}`）；日志/进度条自动禁用
- **root.go 变更**：flags 注册移到 `init()`（原在 `Execute()` 中，导致测试无法调用 `rootCmd.Execute()`）
- `internal/service/query.go`（新增）：`GetStockSnapshot` / `GetKlineHistory`（limit 默认 30、fields 过滤、NaN→null）/ `ScreenJSON` / `BuildCandidates`（原 cmd/screen.go 并发筛选逻辑下沉，`IndicatorSnapshot` 新增 `BuyScore` 字段）/ `GetDBInfo` / `indicatorFieldsMap`（92 指标字段 snake_case 映射，NaN/Inf→null）
- `internal/db/` 新增 DAO 方法：`IndicatorsDAO.GetHistory` / `GetLatestDateAll`、`KlineDAO.Count`、`StockDAO.Count`、`SyncLogDAO.HasSuccessToday`（当日幂等检查）/ `LatestFinishedAt`、`Database.Path()`（`GetDBInfo` 需要文件大小）

### 1. K线拉取默认近 3 年
- `internal/service/fetch.go` 新增 `ThreeYearsAgo()` / `DefaultStartDate()`，新股票默认起始日期为 3 年前（`20060102` 格式），而非 `20000101`
- 已有数据的股票仍从 `NextDay(latestDate)` 增量拉取

### 2. calc 单一全量覆盖模式（原两种模式已合并）
- `internal/service/calculate.go` 已删除 `CalcMode` 类型及 `ModeIncremental`/`ModeFull`（原增补模式为省计算量，后因增补容易漏算且指标一致性要求全量，决定只保留全量）
- `computeAndStore(database, code, period)`：读取全部K线，计算全部指标，全量 upsert 覆盖
- `CalculateAll(database, period, codes, concurrency)` / `CalculateAllWithProgress(..., progress)` 不再接收 mode 参数
- CLI `sync calc --all` 选择全部股票；`--full` 标志已删除

### 3. sync_log 实现
- `internal/db/sync_log.go`：`SyncLogEntry` / `SyncLogDAO`（`Insert` / `Recent`），时间戳使用 `datetime('now','localtime')`
- CLI 层 `cmd/sync.go` 新增 `logSync()` 辅助函数，sync daily / sync update / sync calc 命令完成后自动记录 sync_log（状态 success / failure，含错误消息）

### 4. stocks 表 industry / market 实现
- `internal/crawler/model.go`：`Stock` 新增 `Industry string \`json:"f100"\``（ API `f100` 字段）
- `internal/crawler/model.go` 新增 `MarketFromCode(code string) string`：根据代码前缀推导市场（沪市主板/深市主板/创业板/科创板）
- `internal/service/fetch.go`：`SyncStockList` 写入 `Industry` 和 `Market` 字段
- `area` 字段：schema 和 `db.Stock` 中已删除。行情列表 API 不返回地域数据

### 5. CLI calc 参数变更
- `--full` 标志已删除：calc 仅保留全量覆盖，`--all` 标志描述改为"计算所有已有数据的股票（读取全部K线，全量覆盖写入所有指标行）"

### 6. CLI 目录迁移至 cobra 官方风格
- `internal/cli/*` 整体迁移到 `cmd/`（package `cli` → `cmd`），与 `cobra-cli init` 生成的结构一致
- `cmd/gostock/main.go` 提到根目录 `main.go`，直接 `go build .` 构建
- `--verbose` 标志现在真正生效：调用 `setVerbose()` 将 slog 级别切换为 Debug，各关键操作输出 `logDebug` 日志

### 7. 删除 schema.sql，改用 GORM AutoMigrate
- 移除 `internal/db/schema.sql`（362 行纯 SQL DDL）和 `//go:embed schema.sql`
- `InitSchema()` 改为调用 `AutoMigrate` 通过模型 struct 标签自动创建/迁移全部 9 张表
- 所有 db 模型（`Stock`、`KlineRow`、`IndicatorRow`、`Strategy`、`SyncLogEntry`）补充了 `not null` / `default` GORM 标签

### 8. 日志升级为 slog
- `cmd/log.go` 使用 `log/slog` 结构化日志，自定义 `cliHandler` 格式化输出 `[时间] 消息`
- 日志分级：`logf`→Info、`logOK`→Info（带 ✔）、`logFail`→Error、`logDebug`→Debug
- `--verbose` 时输出 Debug 级别日志，覆盖各命令的启动参数、进度、完成信息

### 9. screen / strategy run 支持并发
- `screen` 子命令：改用 channel 信号量 + `sync.WaitGroup` 并发筛选，使用 `concurrency` 参数
- `strategy run`：同样改为并发筛选，带进度条
- 两条命令筛选期间均显示 `ProgressBar`，由 `--no-progress` 控制

### 10. 补齐缺失能力
- `update --from <日期>`：`internal/service/fetch.go` 新增 `fetchAndStoreCodesWithOptions` / `FetchAndStoreBatchFullWithProgress`，`from` 支持 `YYYYMMDD` 或 `YYYY-MM-DD`，忽略已有最新数据强制回补
- `update --adjust <none/qfq/hfq>`（默认 qfq）：`cmd/update.go` 的 `parseAdjust` 解析
- `screen --sort-by <字段>`：`internal/service/screen_output.go` 新增 `SortCandidates`（升序，字段 rsi/macd/cci/close/change_pct/volume/ma20，未知字段回退 rsi）
- `screen --limit <N>` 与 `--output <table/csv/json>`（默认 table）：新增 `internal/service/screen_output.go`（`WriteScreenTable`/`WriteScreenCSV`/`WriteScreenJSON`），`cmd/screen.go` 抽出共用 `renderCandidates()`
- `strategy run --output <table/csv/json>` 与 `--limit <N>`：`cmd/strategy.go` 复用 `renderCandidates`
- `export --all`（与 `--codes` 互斥；空 codes 时本来即导出全部）与 `--format table`：`internal/service/export.go` 新增 `WriteTable`（tabwriter）

### 11. 指标对齐东方财富官网（RSI / DMI / OBV / SAR）
将 4 类与官网结果不一致的指标改为东方财富/通达信公式（替换 talib 标准算法；DMI/OBV 重构为 talib 原语组合，数值不变）：
- **RSI**（`internal/indicators/helper.go`）：新增 `SMAEM(data,n,m)` 实现通达信平滑 `Y=(X*M+Y'*(N-M))/N`；`RSI` 改用 `SMAEM(涨跌幅, N, 1)`（Wilder 平滑），公式 `SMA(MAX(CLOSE-LC,0),N,1)/SMA(ABS(CLOSE-LC),N,1)*100`，替代原来的简单平均 SMA 平滑
- **DMI**（`internal/indicators/calculator.go` 的 `DMI`）：通达信版组合实现——`PDI/MDI` 用 `SUM(TR,14)`/`SUM(+DM,14)` 滚动求和、`DX=|PDI-MDI|/(PDI+MDI)*100`、`ADX=MA(DX,6)`、`ADXR=(ADX+REF(ADX,6))/2`，替代 talib 的 Wilder 平滑（EMA14）版本。重构改为用 talib 原语组合（`talib.TRange` + `talib.PlusDM/MinusDM(period=1)` 取逐根原始 ±DM + `talib.Sum(14)` + `SMA`），数值与旧手写版完全一致（`TR[0]=H-L`、ADX 在 bar 18 前清零两个细节保持）
- **OBV**（`internal/indicators/calculator.go` 的 `OBV`）：通达信版——首日为 0、涨加 VOL / 跌减 VOL / 平盘不变（`SUM(IF(CLOSE=REF(CLOSE,1),0,VA),0)`），替代 talib `Obv`（首日=VOL[0]）。重构改用 `talib.Obv` 再整体减去常量 `volumes[0]` 偏移，数值与旧手写版逐位一致；OBV_MA 仍为 `SMA(obv,30)`
- **SAR**（`internal/indicators/calculator.go` 的 `SAR`）：手写通达信版 `SAR(4,2,20)`——前 4 根极值判断初始趋势（创新高→SAR=前 4 根最低价/EP=前 4 根最高价，否则反向），AF 从 0.02 起步、每创新极值 +0.02、上限 0.20，反转时 SAR=前波 EP 且 AF 重置，替代 talib `Sar(0.02,0.2)`（从第 1 根强制假设上涨）
- 新增测试文件 `internal/indicators/indicators_em_test.go`（8 个测试）：`SMAEM`/`RSI`/`DMI`（涨、跌两向）/`OBV`/`SAR`（上涨、反转、初始下跌）对齐断言，手工推导期望值
- **注意**：OBV 是累加量，绝对值依赖历史起点——官网从上市日累加，本工具默认仅拉近 3 年，算法一致但绝对值仍可能不同（形态一致）；如需完全对齐需 `update --from <上市日> --codes <代码>` 拉全量历史后 `calc --full` 重算

### 13. 输出格式全面切换为 TOON（`github.com/toon-format/toon-go`）
TOON（Token-Oriented Object Notation）是紧凑序列化格式，面向 LLM 减少 token 消耗：
- **`query` 组**（stock/kline/screen/info）：默认输出由 JSON 改为 TOON，新增持久化标志 `--format toon/json`（默认 toon）；错误输出跟随格式（TOON 为 `error: msg`，JSON 为 `{"error":"..."}`）
- **`export --format`**：新增 `toon` 选项，默认由 `csv` 改为 `toon`（`WriteTOON`）
- **`strategy run --output`**：新增 `toon` 选项，默认由 `table` 改为 `toon`（`renderCandidates` 增加 toon 分支 → `WriteScreenTOON`）
- **service 层**：`internal/service/query.go` 的 6 个输出 struct（`StockSnapshot`/`KlineHistory`/`CandidateOut`/`ScreenResult`/`PeriodInfo`/`DBInfo`）补充 `toon` struct tag；`export.go` 重构出 `exportRowMaps`、`screen_output.go` 重构出 `candidateMaps` 供 JSON/TOON 双写共用
- **注意**：toon 库不读取 `json` tag（缺 `toon` tag 时用 Go 字段名），新增输出 struct 必须成对维护 `json`+`toon` tag；`toon.Marshal` 输出不带结尾换行（与 `json.Encoder` 不同），所有 Writer 已手动补 `\n`；NaN/Inf 由 toon 编码为 `null`（JSON 会报错，TOON 更健壮）

### 14. expr 表达式选股 + 策略文件导入导出
- **表达式引擎**（`internal/service/expr/`）：接入 `github.com/expr-lang/expr`，`--filter` 支持任意字段比较/算术/逻辑/`prev.` 前缀引用前一日/`cross_up()`/`cross_down()` 函数；`Engine` 带编译缓存，`BuildEnv` 处理 NaN/Inf→0、prev 缺失零值化
- **screen 重构**：`internal/service/screen.go` 删除 `ScreenFilter`/`ParseFilters` 固定 17 条件，改为 `ScreenByExpr(candidates, program, engine)`；`Candidate` 持有 `Cur`/`Prev` 完整 `IndicatorRow` + `Kline`，输出字段全量可选
- **strategy**：`db.Strategy` 存 `FilterExpr`（删除 `Filters` JSON）；`internal/service/strategy_file.go` 新增 `ImportStrategiesFromFile`/`ExportStrategiesToFile`，按扩展名自动识别 YAML/TOML/JSON，同名 upsert、空表达式跳过；CLI 新增 `strategy import <file>` / `export --output`
- **候选输出字段化**（`screen_output.go`）：`candidateGetters` 全字段 getter map（~92 指标 + K线字段 + `buy_score`/`sell_score`），`defaultScreenFields` 仅 K 线字段（open/close/high/low/volume/turnover/change_pct/amplitude/change_amt/turnover_rate），code/date 恒包含；`WriteScreenCSV/JSON/TOON/Table` 均透传 `fields []string`，未知字段静默跳过；`ScreenResult.Candidates` 由 `CandidateOut` struct 改为 `[]map[string]interface{}`（`CandidateOut` 已删除）
- **CLI**：`query screen --fields`、`strategy run --fields`（逗号分隔；`--filter` 改为单表达式字符串），`renderCandidates` 增加 fields 参数

### 15. 选股/策略输出默认改为 K 线字段
- 背景：`strategy run` 旧默认输出固定 15 个指标字段（boll/macd/kdj 等），用户难以理解且不可定制
- 默认输出改为 K 线字段（open/close/high/low/volume/turnover/change_pct/amplitude/change_amt/turnover_rate + 恒含 code/date），`--fields` 可按需挑选任意指标字段（如 `--fields rsi,ma20,obv`）
- 涉及 `internal/service/screen_output.go`（`resolveScreenFields`/`candidateMap`）、`internal/service/query.go`（`ScreenJSON` 增加 fields 参数、`ScreenResult` map 化）、`cmd/render.go`/`cmd/query.go`/`cmd/strategy.go`（`--fields` 标志）
- 注意：`query screen`/`strategy run` 默认不再输出指标字段；需要指标时显式 `--fields`。`export --with-indicators` 不受影响

## 架构（四层）

```
cmd/  →  service/  →  db/         （自底向上）
                ↘ crawler/  indicators/  （被 service 复用）
```

### main.go
入口：`func main() { cmd.Execute() }`。

### cmd/
CLI 层，使用 `spf13/cobra`，与官方 `cobra-cli init` 风格一致。
- `root.go`：根命令定义 + 全局参数（`--db`、`--verbose`、`--concurrency`、`--no-progress`、`--quiet`），flags 在 `init()` 注册
- `initdb.go`：`init-db` 子命令
- `sync.go`：`sync` 命令组（cron/人类用）：`daily`（一键每日，幂等）/`update`（增量抓取 K 线，`--codes`/`--all`/`--from`/`--adjust`）/`calc`（全量覆盖计算指标，`--codes`/`--all`）/`list-stocks`，自动记录 sync_log
- `query.go`：`query` 命令组（agent 用，默认 TOON，`--format toon/json`）：`stock`/`kline`/`screen`/`info`
- `render.go`：`renderCandidates`（screen/strategy 共用输出）
- `export.go`：`export` 子命令（`--codes`/`--format`/`--output`/`--with-indicators`/`--from`/`--to`）
- `strategy.go`：`strategy` 管理，包含 `save`/`load`/`list`/`delete`/`run` 子子命令，`run` 支持并发筛选
- `log.go`：slog 结构化日志封装，支持 `--verbose` 时输出 Debug 级别
- `progress.go`：进度条显示，由 `--no-progress` 控制

Handler 只做参数解析→调用 service→格式化输出，业务逻辑放在 service 层。

### internal/service/
业务逻辑层：
- `screen.go`：`ScreenFilter`（17 个筛选条件）、`ParseFilters`、`Screen`、`Candidate`
- `export.go`：`BuildExportRows`、`WriteCSV`、`WriteJSON`、`WriteTOON`、`WriteTable`、`ExportRow`
- `calculate.go`：`computeAndStore`（读取全部K线，全量覆盖写入所有指标行）、`CalculateAll` / `CalculateAllWithProgress`（多只并发计算）
- `fetch.go`：`SyncStockList`（全量市场列表同步）、`FetchAndStoreBatch`（增量 K 线拉取+落库）、`IsTradableAShare`、`FilterTradableStocks`、`CrawlerKlineToRow`

### internal/db/
存储层（SQLite，单文件，默认 `./gostock.db`，使用 GORM + `modernc.org/sqlite` 纯 Go 驱动）：
- `db.go`：`Database`（`Open`/`OpenInMemory`/`InitSchema`/`TableExists`/`Close`），`Open` 自动设置 PRAGMA（WAL、auto_vacuum=INCREMENTAL、cache_size=-20000、synchronous=NORMAL、temp_store=MEMORY、busy_timeout=5000）以及 `SetMaxOpenConns(1)` 防止并发写 SQLITE_BUSY。表结构使用 GORM `AutoMigrate` 通过模型 struct 标签自动创建/迁移，无原生 SQL 文件
- `kline.go`：`KlineRow`、`KlineDAO`、`Period`（`KlineTable()`/`IndicatorsTable()`），包含 `NextDay`/`YYYYMMDDToISO` 日期工具
- `indicator.go`：`IndicatorRow`（92 字段，列名用 GORM tag 显式指定）、`IndicatorsDAO`（`BulkUpsert`/`Count`/`GetRow`/`GetLatestWithPrev`/`DistinctCodes`/`GetLatestDate`）
- `stock.go`：`Stock`、`StockDAO`（`Upsert`/`Get`/`AllCodes`/`BulkUpsert`）
- `strategy.go`：`Strategy`、`StrategyDAO`（`Save`/`Get`/`List`/`Delete`），Filters 序列化为 JSON 字符串存储
- `sync_log.go`：`SyncLogEntry`、`SyncLogDAO`（`Insert`/`Recent`），时间戳使用 `datetime('now','localtime')`。CLI 层的 `sync daily`/`sync update`/`sync calc` 命令自动记录

### internal/crawler/
爬虫层（ HTTP API）：
- `base.go`：`BuildClient`（复用连接池）、`RequestData`（GET 请求封装 + 自动重试 2 次 + 超时 10s）、`setHeaders`
- `model.go`：`Kline`（逗号分隔字符串反序列化）、`Stock`（含 `Industry` 字段）、`StockZhAHist`、`DataJson`、`KlinePeriod`/`AdjustType` 枚举、`Secid` 前缀逻辑、`MarketFromCode`
- `fetcher.go`：`FetchAllMarketQuotes`（分页并发拉取）、`FetchAStockKlineHistory`（单股 K 线历史），`nowMillis` 返回真实时间戳

### internal/indicators/
技术指标计算层。
- **依赖**：`github.com/markcheno/go-talib`（直接依赖），标准指标优先使用 talib，仅 talib 未覆盖的自定义指标才手写。
- `calculator.go`：`ComputeIndicators`（全量指标计算编排）、`IndicatorRowOut`、`KlineInput`、买卖评分/建议逻辑。
  - **直接使用 talib**：`TRIX`、`TEMA`、`ROC`、`WR`（`WillR` 转正值）、`CCI`、`ATR`/`TR`（`TRange`）、`MFI`、`PPO`、Bollinger Bands（`BBands`）、`Sum`（滚动求和）、`Min`/`Max`/`MinMax`（滚动极值）、`Obv`（减去常量偏移对齐首日 0）、`PlusDM`/`MinusDM`（period=1 取逐根原始 ±DM）
  - **组合实现（talib 未覆盖的指标，内部尽量用 talib 原语）**：`CR`（EM 版，前移均线）、`VR`、`PSY`、`BRAR`、`EMV`、`BIAS`、`VWMA`、`MPRICE`、`WT`（WaveTrend）、`Supertrend`、`DPO`、`VHF`、`RVI`、`FI`（Force Index）、`ENE`、`BBI`、`DMA`、`StochRSI`、`DMI`（SUM14+MA6，见近期变更第 11 条）
  - **手写（与 talib 结果不一致，已对齐东方财富/通达信公式，见近期变更第 11 条）**：`SAR`（`SAR(4,2,20)` 前 4 根极值判趋势）
- `helper.go`：`CleanNaN`、`CleanInf`、基础函数 + 中国版指标。
  - **使用 talib**：`SMA`、`EMA`、`MACD`（`MACDEM` 在其上乘以 2）
  - **手写（中国版 EM 实现，与 talib 语义不同）**：`SMAEM`（通达信平滑 `Y=(X*M+Y'*(N-M))/N`，`RSI` 用其 Wilder 平滑形式 `SMAEM(X,N,1)`）、`STOCH`（KDJ 用 EMA 平滑，非标准 Stoch）、`RSI`（`SMA(MAX(CLOSE-LC,0),N,1)/SMA(ABS(CLOSE-LC),N,1)*100`）
  - **其他工具**：`Shift`、`SafeShift`
- 测试文件：
  - `internal/indicators/indicators_em_test.go`：与东方财富/通达信公式对齐的断言测试（SMAEM/RSI/DMI/OBV/SAR，手工推导期望值）
  - `internal/indicators/golden_expected_test.go`：`TestCompositesGolden` 锁定 talib 组合指标（CR/VR/PSY/BRAR/EMV/VWMA/DPO/VHF/RVI/StochRSI）的基准输出，重构必须保持数值一致
- **注意**：`talib.Sum`/`Sma` 的引导位置输出 0 而非 NaN；若输入含 NaN，`talib.Sma`/`Ema` 的种子窗口会被 NaN 污染导致整列变 0（`PSYMA` 旧版因此全为 0，重构后已修复为真实的 `MA(PSY,6)`；`WT1/WT2` 与 `StochRSI_D` 同样因此恒为 0——中间序列 `esaCi`/`stochRsiK` 前导位为 NaN，必须在进入 EMA/SMA 前 `CleanNaN`，已修复并有 golden 测试锁定）

## 关键注意点

- **GORM** 默认将 `KDJ_K` 转为 `kdj__k`（双下划线），所有 IndicatorRow 字段都已通过 `gorm:"column:xxx"` 显式指定列名。
- **NULL 处理**：SQLite 无法存储 `f64::NaN`，NaN 写入会被存为 NULL。IndicatorRow 全部使用 `float64`，GORM 的 `default:0` 在 NULL 读取时自动转换为 0。
- **in-memory 数据库**：`OpenInMemory` 设置了 `SetMaxOpenConns(1)` 以确保整个测试使用同一个 SQLite 内存连接，避免并发 goroutine 获取到不同内存数据库。`Open`（文件数据库）同样设置 `SetMaxOpenConns(1)` 并加 `PRAGMA busy_timeout = 5000` 防止并发写 SQLITE_BUSY。
- **`IsTradableAShare`**：匹配前缀（600/601/603/605/000/001/002/300/301/688），不排除指数。指数过滤由 API 自身完成。应额外包含北交所（830/831/832/833/834/835/836/837/838/839/870/871/872/873/874），Go 版当前未包含，后续需补全。
- **深市沪市 secid**：`6` 开头 → `1.` 前缀，否则 → `0.` 前缀，这是 API 中的 secid 规则。
- **并发控制**：`CalculateAll` 和 `FetchAndStoreBatch` 使用 channel 信号量控制并发数（默认 10）。
- **HTTP** 走 HTTP 而非 HTTPS，行情接口为 `http://push2.eastmoney.com` / `http://push2his.eastmoney.com`。
- **硬编码 Cookie**：`internal/crawler/base.go` 的 `setHeaders()` 写死了带会话令牌的 `Cookie`，会过期；网络请求失败先怀疑 Cookie 失效。不要依赖或暴露它。
- **`nowMillis`** 返回真实时间戳（`time.Now().UnixMilli()`），用于 API 缓存破片参数 `_=ts`。
- **`update --market` 流程**：先 `SyncStockList` 拉取全市场股票列表写入 stocks 表，再取所有代码传入 `FetchAndStoreBatch` 增量拉取 K 线。
- **SQLite 变量限制**：SQLite 单条 INSERT 最多 999 个绑定变量。`IndicatorRow` 有 ~96 字段，所有 `BulkUpsert` 使用 GORM 的 `CreateInBatches` 分批写入（indicator 每批 10 行、kline 每批 50 行、stock 每批 100 行）。
- **`GetLatestDate` NULL 处理**：`MAX(date)` 在无数据时返回 NULL，`Scan` 目标使用 `*string`（而非 `string`）以正确映射 NULL → nil。
- **测试有残余依赖**：`database/sql` 和 `math` 在 `strategy.go` 和 `indicators/helper.go` 等文件中被间接引入，如果新增测试需要确保 import 不遗漏。
- **CLI `sync update` 默认使用 `AdjustQfq`**（`--adjust` 支持 none/qfq/hfq，见第 10 条近期变更）。注意不同复权类型的数据混存在同一张表中，切换复权前建议清空对应表。
- **指标对齐陷阱**：RSI / DMI（PDI/MDI/ADX/ADXR）/ OBV / SAR 四个指标为东方财富/通达信公式（见近期变更第 11 条）。RSI、SAR 及 KDJ 的 `STOCH` 不能回退为 talib 实现（`talib.Rsi`/`Sar`/`Stoch` 与官网结果不一致）；DMI、OBV 已用 talib 原语组合实现且数值与手写版一致，但**不要**替换为 `talib.PlusDI`/`MinusDI`/`Obv`（未做 EM 对齐：Wilder 平滑 ≠ SUM14、首日 = VOL[0] ≠ 0）。若修改这些算法，必须同步更新 `indicators_em_test.go` 中的手工推导断言和 `golden_expected_test.go` 基准。

## 测试策略

- 单元测试：DB DAO 用 `:memory:` SQLite，覆盖 CRUD + upsert + schema idempotency
- service 层用内存 DB + fixture 数据，覆盖选股过滤、导出格式、计算编排
- crawler 层以 JSON 解析反序列化测试为主，HTTP 集成依赖真实 API
- 当前共 103 个测试，全部通过：`go test ./...`
