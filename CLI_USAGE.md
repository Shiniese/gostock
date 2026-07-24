# rustock 命令行工具使用全指南

rustock 是一款面向 A 股市场的量化行情工具，提供 K 线数据同步、技术指标计算、股票条件选股、数据导出和策略管理等核心功能，以下是完整的命令用法说明：

---

## 一、全局通用参数
所有子命令都支持以下全局参数，需放在子命令前使用：
| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--db <PATH>` | 指定 SQLite 数据库文件路径 | `./rustock.db` |
| `-v`/`--verbose` | 增加日志输出详细程度，支持多次叠加（如 `-vv` 表示更高级别的 debug 日志） | 0（仅输出 warning 及以上级别） |
| `--concurrency <NUM>` | 并发请求最大数量，数值越大同步速度越快 | 10 |
| `--no-progress` | 禁用进度条显示，适合后台/脚本执行场景 | 关闭 |
| `-V`/`--version` | 查看版本信息 | - |
| `-h`/`--help` | 查看帮助信息 | - |

---

## 二、核心子命令详解

### 1. 初始化数据库：`init-db`
**功能**：创建数据库并初始化 K 线、指标、策略等所有需要的表结构，首次使用必须先执行该命令。
```bash
# 示例：使用默认路径初始化数据库
rustock init-db

# 示例：指定自定义数据库路径初始化
rustock --db ~/my_stock.db init-db
```

---

### 2. 增量更新 K 线数据：`update`
**功能**：从行情源同步 K 线数据到本地数据库，支持按股票代码、周期、复权类型更新。新增 `--market` 参数支持全市场全量拉取。
#### 参数说明：
| 参数 | 说明 | 互斥说明 |
|------|------|----------|
| `--codes <CODE1,CODE2...>` | 逗号分隔的股票代码列表（如 `600000,000001`） | 与 `--all`、`--market` 互斥 |
| `--all` | 更新数据库中所有已存在 K 线数据的股票 | 与 `--codes`、`--market` 互斥 |
| `--market` | 拉取全市场 A 股列表，自动入库并更新所有股票 K 线（含新发现的股票），天然支持断点续传 | 与 `--codes`、`--all` 互斥 |
| `--period <daily/weekly/monthly>` | K 线周期，支持日/周/月线 | 默认 `daily` |
| `--from <YYYYMMDD>` | 强制从指定日期开始更新，忽略本地已有的最新数据，适合补历史数据 | 可选 |
| `--adjust <none/qfq/hfq>` | 价格复权类型：`none`（不复权）、`qfq`（前复权，推荐）、`hfq`（后复权） | 默认 `qfq` |

#### 示例：
```bash
# 示例1：首次使用，拉取全市场 A 股并更新所有日 K 线（自动入库）
rustock update --market

# 示例2：更新平安银行(000001)和贵州茅台(600519)的日K前复权数据
rustock update --codes 000001,600519

# 示例3：强制更新所有已有股票的周线数据，从2023年1月1日开始
rustock update --all --period weekly --from 20230101

# 示例4：全市场月线不复权更新
rustock update --market --period monthly --adjust none
```

---

### 3. 计算技术指标：`calc`
**功能**：基于本地已有的 K 线数据并行计算 RSI、MACD、KDJ、BOLL、CCI、MA、量比等常用技术指标。利用 `tokio` 异步并行，通过 `--concurrency` 控制并发度，充分利用多核 CPU 加速。
#### 参数说明：
| 参数 | 说明 | 互斥说明 |
|------|------|----------|
| `--codes <CODE1,CODE2...>` | 逗号分隔的股票代码列表 | 与 `--all` 互斥 |
| `--all` | 计算所有股票的指标 | 与 `--codes` 互斥 |
| `--period <daily/weekly/monthly>` | 计算指标对应的 K 线周期 | 默认 `daily` |
| `--recalculate-all` | 强制重新计算全部历史数据的指标，默认只新增计算上次计算后新增的 K 线对应的指标 | 可选 |

#### 示例：
```bash
# 示例1：计算所有股票日线的最新指标（增量计算，速度快）
rustock calc --all

# 示例2：重新计算贵州茅台(600519)所有历史周线的指标
rustock calc --codes 600519 --period weekly --recalculate-all
```

---

### 4. 条件选股：`screen`
**功能**：根据设定的技术指标条件筛选符合要求的股票，支持多条件组合。
#### 基础参数：
| 参数 | 说明 | 默认值 |
|------|------|--------|
| `--period <daily/weekly/monthly>` | 选股使用的 K 线周期 | `daily` |
| `--sort-by <FIELD>` | 按指定字段排序结果（如 `change_pct` 按涨幅排序） | 可选 |
| `--limit <NUM>` | 限制返回结果数量 | 可选 |
| `--output <table/csv/json>` | 结果输出格式：表格/CSV/JSON | `table` |

#### 支持的筛选条件（可任意组合）：
| 条件参数 | 说明 |
|----------|------|
| `--rsi-below <VALUE>` | RSI 指标低于指定值 |
| `--rsi-above <VALUE>` | RSI 指标高于指定值 |
| `--macd-golden-cross` | MACD 出现金叉（DIFF 上穿 DEA） |
| `--macd-death-cross` | MACD 出现死叉（DIFF 下穿 DEA） |
| `--macdh-above <VALUE>` | MACD 柱（MACDH）大于指定值 |
| `--macdh-below <VALUE>` | MACD 柱（MACDH）小于指定值 |
| `--boll-touch-ub` | 收盘价触碰布林线上轨 |
| `--boll-touch-lb` | 收盘价触碰布林线下轨 |
| `--kdj-golden-cross` | KDJ 出现金叉 |
| `--kdj-death-cross` | KDJ 出现死叉 |
| `--cci-cross-above <VALUE>` | CCI 上穿指定阈值（如 `--cci-cross-above 100` 表示突破超买线） |
| `--cci-cross-below <VALUE>` | CCI 下穿指定阈值（如 `--cci-cross-below -100` 表示跌破超卖线） |
| `--close-above-ma20` | 收盘价站在 20 日均线之上 |
| `--close-below-ma20` | 收盘价跌到 20 日均线之下 |
| `--volume-ratio-above <VALUE>` | 量比大于指定值 |
| `--change-pct-above <VALUE>` | 当日涨跌幅大于指定值（如 `--change-pct-above 5` 表示涨幅超5%） |
| `--change-pct-below <VALUE>` | 当日涨跌幅小于指定值（如 `--change-pct-below -3` 表示跌幅超3%） |

#### 示例：
```bash
# 示例1：筛选日线MACD金叉、收盘价在20日均线上方、涨幅超3%的股票，按涨幅倒序输出前10条
rustock screen --macd-golden-cross --close-above-ma20 --change-pct-above 3 --sort-by change_pct --limit 10

# 示例2：筛选周线RSI低于30（超卖）、KDJ金叉的股票，输出为JSON格式
rustock screen --period weekly --rsi-below 30 --kdj-golden-cross --output json

# 示例3：筛选日线CCI上穿100、量比大于2的股票，输出为CSV文件
rustock screen --cci-cross-above 100 --volume-ratio-above 2 --output csv > result.csv
```

---

### 5. 数据导出：`export`
**功能**：将本地数据库中的 K 线和指标数据导出为文件，支持 CSV/JSON/表格格式。
#### 参数说明：
| 参数 | 说明 | 互斥说明 |
|------|------|----------|
| `--codes <CODE1,CODE2...>` | 逗号分隔的股票代码列表 | 与 `--all` 互斥 |
| `--all` | 导出所有股票的数据 | 与 `--codes` 互斥 |
| `--period <daily/weekly/monthly>` | 导出的 K 线周期 | 默认 `daily` |
| `--format <csv/json/table>` | 导出文件格式 | 默认 `csv` |
| `--output <PATH>` | 导出文件路径，不指定则默认输出到终端 | 可选 |
| `--include-indicators` | 导出时包含已计算的技术指标字段 | 默认关闭（仅导出K线基础字段） |
| `--from <YYYY-MM-DD>` | 导出的起始日期 | 可选 |
| `--to <YYYY-MM-DD>` | 导出的结束日期 | 可选 |

#### 示例：
```bash
# 示例1：导出贵州茅台(600519)2023年全年的日线数据，包含指标，保存为CSV
rustock export --codes 600519 --include-indicators --from 2023-01-01 --to 2023-12-31 --output 600519_2023.csv

# 示例2：导出所有股票的周线数据，JSON格式，保存到指定目录
rustock export --all --period weekly --format json --output ./all_weekly.json
```

---

### 6. 选股策略管理：`strategy`
**功能**：保存、管理、复用常用的选股筛选条件，避免每次重复输入复杂参数。

#### 6.1 保存策略：`strategy save`
将当前的选股筛选条件保存为命名策略，后续可直接调用。
```bash
# 命令格式：rustock strategy save <策略名> [--description "策略描述"] <筛选条件列表>

# 示例：保存一个名为"low_rsi"的策略，逻辑是RSI<30+KDJ金叉+收盘价在20日均线上方
rustock strategy save low_rsi --description "RSI超卖反弹策略" --rsi-below 30 --kdj-golden-cross --close-above-ma20
```

#### 6.2 查看策略详情：`strategy load`
查看已保存策略的具体筛选条件：
```bash
# 示例：查看low_rsi策略的详情
rustock strategy load low_rsi
```

#### 6.3 列出所有策略：`strategy list`
查看所有已保存的策略名称和描述：
```bash
rustock strategy list
```

#### 6.4 删除策略：`strategy delete`
删除指定的已保存策略：
```bash
# 示例：删除low_rsi策略
rustock strategy delete low_rsi
```

#### 6.5 运行策略：`strategy run`
执行已保存的选股策略，和直接使用`screen`命令效果一致：
```bash
# 命令格式：rustock strategy run <策略名> [--output 格式] [--limit 数量]

# 示例：运行low_rsi策略，输出前20条结果，格式为表格
rustock strategy run low_rsi --limit 20 --output table
```

---

## 三、典型使用流程
1. 首次使用先初始化数据库：`rustock init-db`
2. 全市场同步（推荐）：`rustock update --market`（拉取全市场A股列表并更新K线）
3. 计算技术指标：`rustock calc --all`
4. 条件选股：`rustock screen --macd-golden-cross --change-pct-above 2`
5. 常用条件保存为策略：`rustock strategy save macd_golden --macd-golden-cross --change-pct-above 2`
6. 后续直接运行策略选股：`rustock strategy run macd_golden`
7. 需要分析时导出数据：`rustock export --codes 600519 --include-indicators --output 600519.csv`

---

## 四、数据库配置说明

| 配置 | 说明 |
|------|------|
| **WAL 模式** | `journal_mode = WAL`，写入性能更优，读写可并发 |
| **INCREMENTAL VACUUM** | `auto_vacuum = INCREMENTAL`，允许逐步回收空间 |
| **缓存** | `cache_size = -20000`（20MB），`temp_store = MEMORY` |
| **时间戳** | 所有时间字段使用运行环境的本地时间，非 UTC |