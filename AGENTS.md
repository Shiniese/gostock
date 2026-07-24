# AGENTS.md

rustock 是一个 Rust 二进制命令行工具，用于**增量抓取**东方财富（East Money）的 A 股行情数据、**计算技术指标**、**条件选股**、**导出数据**以及**管理选股策略**。整体遵循 TDD（先写失败测试，再实现）。

## 工具链
- 使用 `edition = "2024"`（Cargo.toml:4），需要较新的 Rust 工具链（rustc ≥ 1.85，当前 1.96）。若构建报 edition 相关错误，先升级工具链。
- 测试与构建均依赖 Cargo；本环境用 `rtk` 作为 cargo 的包装命令（如 `rtk cargo build` / `rtk cargo test`），等价于 `cargo`。
- 没有 README / CI / 预提交配置。

## 常用命令
- 构建：`cargo build`
- 运行完整 CLI：`cargo run -- --db ./rustock.db <子命令> ...`
- 测试：`cargo test` —— **代码库已有测试（约 66 个，覆盖 db / service / 计算 / 选股 / 策略 / 全量更新 / PRAGMA / 并行计算）**，修改后务必跑通。
- 校验：`cargo check`

## 架构（三层 + 复用层）
```
cli/      →  service/  →  db/    （自底向上）
                ↘ crawler/  indicators/   （被 service 复用，原 demo 模块）
```
- `src/main.rs`：入口，`#[tokio::main] async fn main() -> anyhow::Result<()> { cli::run().await }`。
- `src/cli/`：命令行层
  - `args.rs`：clap 定义，包含 `Cli`、`Commands`（`InitDb`/`Update`/`Calc`/`Screen`/`Export`/`Strategy`）、`StrategyCommands`（`Save`/`Load`/`List`/`Delete`/`Run`），以及 `Period`/`AdjustType`/`OutputFormat` 枚举。
  - `mod.rs`：`run()` 解析参数并分发到各 handler。
  - `handlers/`：`init_db.rs`、`update.rs`、`calc.rs`、`screen.rs`、`export.rs`、`strategy/{save,load,list,delete,run}.rs`。handler 只做参数解析/IO/输出，业务逻辑放在 service。
- `src/service/`：业务逻辑层
  - `fetch.rs`：增量抓取与落库（`fetch_and_store_klines`、`fetch_and_store_batch`、`sync_stock_list`、`log_sync`，以及日期/周期/复权转换）。`sync_stock_list` 用于全量拉取市场股票列表，带 `is_tradable_a_share` 过滤（保留 600/601/603/605/000/001/002/300/301/688 及北交所，排除 B 股/三板/板块指数）。
  - `calculate.rs`：`compute_indicators(klines) -> Vec<IndicatorRow>`，调用 `indicators::calculations` 后逐字段组装。
  - `screen.rs`：`ScreenFilter`（17 个筛选条件）、`ScreenCandidate`、`parse_filters`（解析 `"rsi_below=30"` 之类的过滤串）、`collect_candidates`、`screen`。
  - `export.rs`：`build_export_rows` + `write_csv`/`write_json`。
- `src/db/`：存储层（SQLite，单文件，默认 `./rustock.db`，使用 `rusqlite` 的 `bundled` 特性）
  - `schema.sql`：全部 9 张表 DDL（`stocks`、`kline_daily/weekly/monthly`、`indicators_daily/weekly/monthly`、`strategies`、`sync_log`）。
  - `mod.rs`：`Database`（`open`/`open_in_memory`/`init_schema`），并 `pub mod` 各 DAO。`open` 自动设置 PRAGMA（WAL、auto_vacuum=INCREMENTAL、cache_size=-20000、synchronous=NORMAL、temp_store=MEMORY）。
  - `kline.rs`：`KlineRow`、`KlineDao`、`Period{ Daily, Weekly, Monthly }`（`table_name()`）。
  - `indicators.rs`：`IndicatorRow`（84 字段，字段顺序与 `schema.sql` 严格一致）、`IndicatorsDao`（`bulk_upsert`/`count`/`get_row`/`get_latest_with_prev`/`distinct_codes`）、`read_indicator_row`（位置式读取，NULL→0.0）。
  - `stocks.rs`、`sync_log.rs`、`strategies.rs`：对应 DAO。
- `src/crawler/`（原 demo，被 service 复用）：`fetcher.rs`（公开 API）、`base.rs`（带重试的请求，超时 5s、最多重试 2 次）、`model.rs`（东方财富原始 `Kline`）。
- `src/indicators/`（原 demo，被 service 复用）：`calculations.rs`（封装 `kand`）、`helper.rs`（清洗 NaN/Inf、偏移、滚动工具）。

## 关键注意点（易踩坑）
- **两个同名 `Kline`**：`crate::model::Kline`（富结构，带 `stock_indicator`）与 `crate::crawler::model::Kline`（东方财富原始解析）**不是同一个类型**。本项目数据流水使用的是 `crawler::model::Kline` → `db::kline::KlineRow`；`model::Kline` 当前未被使用，引用时务必确认。
- **硬编码 Cookie**：`src/crawler/base.rs` 的 `set_headers()` 写死了带会话令牌的 `Cookie`，会过期；网络请求失败先怀疑 Cookie 失效。不要依赖或暴露它。
- **走 HTTP 而非 HTTPS**：行情接口为 `http://push2.eastmoney.com` / `http://push2his.eastmoney.com`，运行需外网。
- **`secid` 市场前缀**：`fetch_a_stock_kline_history` 中代码以 `6` 开头用 `1.` 前缀、否则用 `0.`，这是东方财富 secid 规则，新增代码要保持一致。
- **`kand` 调用约定**：指标函数普遍要求传入多个显式输出缓冲区（即使结果不用也要声明），计算后需手动 `clean_nan`/`clean_inf`。新增指标时严格匹配 `kand::ohlcv` 的函数签名。
- **KDJ 已自行实现，勿改回 kand 的 `stoch`**：`indicators/calculations.rs` 的 `stoch` 已被重写为 NaN 安全的版本。原因——kand 的 `stoch` 在 `fast_k` 数组带前导 NaN 时，其链式 `sma` 会把 NaN 一直传播，最终结果全 0（之前线上表现就是 kdjk/kdjd 恒为 0）。新实现用 `sma_nan_safe` 处理前导 NaN。若未来升级 kand 版本，先验证 KDJ 不再全 0 再考虑回退。
- **SQLite 无法存储 `f64::NaN`**：NaN 写入会被存成 NULL。读取端 `read_indicator_row` 已对 82 个浮点字段做 `NULL → 0.0` 兜底（与 `clean_nan` 约定一致）。新增需要落库的浮点字段时，**读取逻辑同样要容忍 NULL**，否则会 `Invalid column type Null` 报错。`compute_indicators` 不做写入前清洗（保持简单），靠读取端兜底。
- **`--all` / 默认筛选基于 kline 表而非 stocks 表**：`update --all`、`calc --all`、以及 `screen` 的目标代码都来自 `kline_daily` 的 `DISTINCT code`（即“库里已有数据”的股票）。`stocks` 表不在更新流程中填充，不要用它做全量枚举。`update --market` 会先拉全市场股票列表写入 `stocks` 表，再取所有代码进行增量更新。
- **`update` 增量防呆**：已是最新时，下一次更新的起始日 = 最新日期+1 会超过今日，导致对东方财富的请求区间倒置而报错。已在 `fetch_and_store_batch` 中加 `start_yyyymmdd > end_date` 提前返回（视为“已最新”，计入 success），重跑 `update --all` 不会再报 failed。
- **`tracing` 未初始化**：依赖了 `tracing` 但没有初始化 subscriber，目前直接 `println!` 输出，日志不会按 tracing 规则生效。
- **测试 fixtures**：`indicators`/`db` 的测试大量使用 `Database::open_in_memory()` + `init_schema()`，不依赖网络；只有真实 `update` 才联网。新增数据库相关测试优先用内存库。
- **`calc` 已并行化**：`cli/handlers/calc.rs` 使用 `tokio::spawn` + `Semaphore` 并发计算，`compute_indicators` 在 `spawn_blocking` 中执行，通过 `cli.concurrency`（默认 10）控制并发度。每支股票在独立 SQLite 连接中读取 klines，结果在主连接串行写入。
- **SQLite PRAGMA**：`Database::open` 自动设置 WAL 模式、auto_vacuum=INCREMENTAL、cache_size=-20000、synchronous=NORMAL、temp_store=MEMORY。
- **时间戳统一为本地时间**：`stocks.updated_at`、`sync_log.started_at/finished_at`、`strategies.created_at/updated_at` 均使用 `datetime('now', 'localtime')` 而非 `CURRENT_TIMESTAMP`（UTC）。

## 新增功能的标准流程（TDD）
1. 在 `cli/args.rs` 增加子命令/参数（如需）。
2. 在 `service/` 写纯业务逻辑 + 失败单测（先红后绿）。
3. 在 `db/` 补 DAO 与单测（如需新表，先改 `schema.sql` 再改 DAO）。
4. 在 `cli/handlers/` 写薄 handler（参数解析 + 调用 service + 输出），handler 内尽量不放业务逻辑。
5. `cargo test` 全绿后，用真实库做一次端到端冒烟（`init-db → update → calc → screen/export/strategy`）。
