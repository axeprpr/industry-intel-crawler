# Industry Intel Crawler

一个基于 Go 的行业情报爬虫项目骨架，优先覆盖以下高优先级数据：

- `P0` 产业政策发布
- `P0` 企业舆情/新闻
- `P0` 行业新闻聚合
- `P0` 行业 PPI / 价格指数
- `P1` 行业头部企业动态
- `P1` 行业融资 / 并购事件

项目重点是先把数据资产目录、统一数据结构、任务注册、调度和入库打通（支持 SQLite / PostgreSQL），后续再逐步替换 mock collector 为真实采集器。
当前还包含一个基于 `satnaing/shadcn-admin` 的简单展示层，位于 `web/`。

## 目录结构

```text
industry-intel-crawler/
├── cmd/industry-intel/
├── config/
│   └── data_assets.yaml
│   └── industries.yaml
│   └── key_companies.yaml
│   └── keywords.yaml
├── data/
├── internal/
│   ├── api/
│   ├── app/
│   ├── catalog/
│   ├── collector/
│   ├── config/
│   ├── model/
│   ├── scheduler/
│   └── storage/
└── go.mod
```

## 数据结构设计

### 1. 事件流模型 `intelligence_event`

统一承载：

- 政策发布
- 企业动态
- 融资 / 并购
- 企业舆情
- 行业新闻

核心字段：

- `event_type`: `policy`, `company_update`, `funding_mna`, `company_sentiment`, `industry_news`
- `industry_code`, `industry_name`
- `region_code`, `region_name`
- `company_id`, `company_name`
- `title`, `summary`, `content`
- `published_at`, `collected_at`
- `source_name`, `source_url`
- `importance`, `sentiment`, `dedupe_key`

### 2. 指标时序模型 `indicator_observation`

统一承载：

- PMI / 景气指数
- PPI / 价格指数
- 产量 / 产能利用率
- 用电量
- 进出口总额
- 平均财务指标
- 平均税负率
- 司法风险基准
- 注吊销 / 新设统计

核心字段：

- `indicator_code`, `indicator_name`
- `industry_code`, `industry_name`
- `region_code`, `region_name`
- `period_type`: `day`, `month`, `quarter`, `year`
- `period_value`: 例如 `2026-03`、`2026-Q1`
- `value`, `unit`
- `source_name`, `source_url`
- `collected_at`

### 3. 主体与维度表

- `industry_dimension`: 行业编码、名称、层级、上级行业
- `region_dimension`: 国家 / 省 / 市区划
- `company_dimension`: 企业统一编码、证券代码、行业归属、是否头部企业
- `source_registry`: 数据来源、抓取方式、更新频率、可信度、优先级

## 建议的数据源路线

优先接入：

1. 政策类
- 国务院、发改委、工信部、财政部、各省市政府公开发布站

2. 新闻 / 舆情类
- 主流财经媒体 RSS / API
- 公司公告、交易所公告、企业官网新闻中心

3. 融资 / 并购
- 企业公告、交易所公告、创投数据库、工商变更事件

4. PPI / 宏观指标
- 国家统计局、海关总署、国家能源局、中电联、行业协会

## 行业基础配置

项目已内置一套适合中国行业情报抓取的初始配置：

- [industries.yaml](/root/industry-intel-crawler/config/industries.yaml)
  一级行业 11 个，二级行业约 45 个，覆盖新能源、半导体、医药健康、汽车、石化化工、钢铁有色、电力公用事业、物流供应链、数字经济等。
- [key_companies.yaml](/root/industry-intel-crawler/config/key_companies.yaml)
  为核心二级行业预置头部企业名单，便于企业动态、舆情、融资并购归类。
- [keywords.yaml](/root/industry-intel-crawler/config/keywords.yaml)
  为各行业定义政策、新闻、企业事件、指标关键词，后续可直接用于搜索抓取和分类规则。

建议使用方式：

1. 采集器先按一级行业跑，再逐步细化到二级行业。
2. 新闻和政策先用 `industry aliases + keywords` 做粗筛。
3. 企业舆情和企业动态使用 `key companies + aliases` 做实体识别。
4. 后续真实采集器接入时，把行业、企业、关键词统一映射到这三份配置。

## 快速开始

```bash
cd /root/industry-intel-crawler
go mod tidy
go run ./cmd/industry-intel show-assets
go run ./cmd/industry-intel init-db
go run ./cmd/industry-intel run-once policy_release
go run ./cmd/industry-intel seed-demo
go run ./cmd/industry-intel serve
```

使用 PostgreSQL：

```bash
# 1) 启动本地 PostgreSQL（示例）
docker run -d --name industry-intel-pg \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=industry_intel \
  -p 5432:5432 postgres:16

# 2) 配置数据库连接
export DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/industry_intel?sslmode=disable'

# 3) 初始化并运行
go run ./cmd/industry-intel init-db
go run ./cmd/industry-intel seed-demo
go run ./cmd/industry-intel serve
```

一键构建并以前后端单体方式运行：

```bash
cd /root/industry-intel-crawler
bash scripts/build_all.sh
bash scripts/start_all.sh
```

说明：

- `scripts/build_all.sh` 会执行 Go 测试并打包前端到 `web/dist`
- `scripts/start_all.sh` 会由 Go 后端同时托管 `/api` 和前端静态页面
- `scripts/start_all.sh` 默认监听 `0.0.0.0`，优先使用 `8080`，若端口被占用会自动顺延到下一个可用端口
- 启动时会打印局域网访问地址，例如 `http://192.168.3.222:8081`
- 生产使用时只需要启动一个 Go 进程

如需手动指定地址和端口：

```bash
cd /root/industry-intel-crawler
BIND_HOST=0.0.0.0 PORT=8081 bash scripts/start_all.sh
```

启用模型增强解析：

```bash
export OPENAI_API_KEY=your_api_key
export OPENAI_MODEL=gpt-5-mini
export OPENAI_REASONING_EFFORT=low
```

也兼容 OpenAI-compatible 变量名：

```bash
export MODEL_API_KEY=your_api_key
export MODEL_BASE_URL=http://your-compatible-endpoint
export MODEL_NAME=your-model-name
```

当前模型增强会在已抓到候选事件后，对以下类型做结构化补强：

- `company_sentiment`
- `head_company_updates`
- `funding_mna`

增强内容包括：

- 更自然的摘要
- 重要性判断
- 情绪判断
- 地区补充
- 结构化字段抽取
  例如融资并购中的 `deal_type`、`amount`、`counterparty`、`stage`

前端开发：

```bash
cd /root/industry-intel-crawler/web
corepack pnpm install
corepack pnpm dev
```

默认地址：

- 单体运行页面: `http://localhost:8080`
- 开发模式 Vite UI: `http://localhost:5173`

## 当前可运行能力

- 读取数据资产清单
- 初始化 SQLite / PostgreSQL 数据库
- 注册示例采集任务
- 单次执行或启动 Cron 调度器
- 提供仪表盘 API
- 提供基于 shadcn-admin 的前端展示层

示例任务目前只产出 mock 数据，用来验证项目结构。下一步可以优先接这三类真实源：

1. 政策站点采集器
2. 媒体/RSS 新闻聚合采集器
3. 国家统计口径 PPI 指标采集器

当前已接入的第一批真实源：

- 政策发布：`gov.cn` 最新政策 JSON 列表
- 行业新闻：`news.cn/energy`、`news.cn/tech`、`news.cn/auto`、`news.cn/digital`、`news.cn/money` 等列表页聚合
- 企业舆情：基于头部企业别名匹配的新闻聚合
- 头部企业动态：基于头部企业匹配与重大事项关键词筛选
- 融资并购：基于融资/并购关键词与行业、企业匹配
- 行业 PPI：`stats.gov.cn` 数据发布页 + 月度工业生产者出厂价格文章正文解析

说明：

- 政策采集当前按标题做行业关键词匹配，并对命中文章补详情页摘要抽取，后续建议继续补更细的地区识别。
- 行业新闻、企业舆情、头部企业动态、融资并购已经开始尝试详情页摘要抽取，但不同站点正文结构差异较大，仍需持续优化。
- PPI 采集当前优先沉淀全国口径的同比、环比，以及工业生产者购进价格同比、环比，后续再扩展到更细行业分类与更多价格口径。
