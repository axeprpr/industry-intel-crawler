package collector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"

	"industry-intel-crawler/internal/company"
	"industry-intel-crawler/internal/config"
	"industry-intel-crawler/internal/llm"
	"industry-intel-crawler/internal/model"
	"industry-intel-crawler/internal/taxonomy"
)

type Collector interface {
	Collect() (model.CrawlResult, error)
}

type httpFetcher interface {
	Do(req *http.Request) (*http.Response, error)
}

type listSource struct {
	Name string
	URL  string
	Kind string
}

type realPolicyCollector struct {
	settings config.Settings
	client   httpFetcher
	sources  []listSource
}

type realIndustryNewsCollector struct {
	settings config.Settings
	client   httpFetcher
	sources  []listSource
}

type realCompanySentimentCollector struct {
	settings config.Settings
	client   httpFetcher
	sources  []listSource
}

type realHeadCompanyUpdatesCollector struct {
	settings config.Settings
	client   httpFetcher
	sources  []listSource
}

type realFundingMNACollector struct {
	settings config.Settings
	client   httpFetcher
	sources  []listSource
}

type realPPICollector struct {
	client  httpFetcher
	listURL string
}

type mockPolicyCollector struct{}
type mockIndustryNewsCollector struct{}
type mockCompanySentimentCollector struct{}
type mockHeadCompanyUpdatesCollector struct{}
type mockFundingMNACollector struct{}
type mockPPICollector struct{}

func Registry(cfg config.Settings) map[string]Collector {
	client := &http.Client{Timeout: 15 * time.Second}
	newsSources := []listSource{
		{Name: "xinhuanet_energy", URL: "https://www.news.cn/energy/", Kind: "html"},
		{Name: "xinhuanet_tech", URL: "https://www.news.cn/tech/", Kind: "html"},
		{Name: "xinhuanet_fortune", URL: "https://www.news.cn/fortune/", Kind: "html"},
		{Name: "xinhuanet_auto", URL: "https://www.news.cn/auto/", Kind: "html"},
		{Name: "xinhuanet_digital", URL: "https://www.news.cn/digital/", Kind: "html"},
		{Name: "xinhuanet_money", URL: "https://www.news.cn/money/", Kind: "html"},
	}
	return map[string]Collector{
		"policy_release": realPolicyCollector{
			settings: cfg,
			client:   client,
			sources: []listSource{
				{Name: "gov_cn_policy", URL: "https://www.gov.cn/zhengce/zuixin/ZUIXINZHENGCE.json", Kind: "json"},
				{Name: "miit_policy", URL: "https://www.miit.gov.cn/zwgk/zcwj/wjfb/index.html"},
			},
		},
		"industry_news": realIndustryNewsCollector{
			settings: cfg,
			client:   client,
			sources:  newsSources,
		},
		"company_sentiment": realCompanySentimentCollector{
			settings: cfg,
			client:   client,
			sources:  newsSources,
		},
		"head_company_updates": realHeadCompanyUpdatesCollector{
			settings: cfg,
			client:   client,
			sources:  newsSources,
		},
		"funding_mna": realFundingMNACollector{
			settings: cfg,
			client:   client,
			sources:  newsSources,
		},
		"industry_ppi": realPPICollector{
			client:  client,
			listURL: "https://www.stats.gov.cn/sj/zxfb/",
		},
	}
}

func DemoRegistry() map[string]Collector {
	return map[string]Collector{
		"policy_release":       mockPolicyCollector{},
		"industry_news":        mockIndustryNewsCollector{},
		"company_sentiment":    mockCompanySentimentCollector{},
		"head_company_updates": mockHeadCompanyUpdatesCollector{},
		"funding_mna":          mockFundingMNACollector{},
		"industry_ppi":         mockPPICollector{},
	}
}

func (c realPolicyCollector) Collect() (model.CrawlResult, error) {
	matcher, err := taxonomy.NewMatcher(c.settings.IndustriesPath, c.settings.KeywordsPath)
	if err != nil {
		return model.CrawlResult{}, err
	}

	events := make([]model.IntelligenceEvent, 0, 24)
	seen := map[string]struct{}{}
	for _, source := range c.sources {
		items, fetchErr := fetchList(source, c.client)
		if fetchErr != nil {
			continue
		}

		for _, item := range items {
			if !looksLikePolicy(item.Title, item.URL) {
				continue
			}
			industry, ok := matcher.Match(item.Title)
			if !ok {
				continue
			}
			key := dedupe("policy_release", item.URL)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			summary, content := summarizeAndContent(c.client, item.URL, "从官方政策列表页抓取")
			events = append(events, model.IntelligenceEvent{
				EventType:    "policy",
				IndustryCode: industry.Code,
				IndustryName: industry.Name,
				RegionCode:   "CN",
				RegionName:   "中国",
				Title:        item.Title,
				Summary:      summary,
				Content:      content,
				Importance:   "high",
				SourceName:   source.Name,
				SourceURL:    item.URL,
				DedupeKey:    key,
				PublishedAt:  coalesceTime(item.PublishedAt),
				CollectedAt:  time.Now(),
			})
			events[len(events)-1] = maybeEnrichEvent(c.settings, events[len(events)-1])
			if len(events) >= 20 {
				break
			}
		}
	}

	return model.CrawlResult{AssetCode: "policy_release", Events: events}, nil
}

func (c realIndustryNewsCollector) Collect() (model.CrawlResult, error) {
	matcher, err := taxonomy.NewMatcher(c.settings.IndustriesPath, c.settings.KeywordsPath)
	if err != nil {
		return model.CrawlResult{}, err
	}

	events := make([]model.IntelligenceEvent, 0, 30)
	seen := map[string]struct{}{}
	for _, source := range c.sources {
		items, fetchErr := fetchList(source, c.client)
		if fetchErr != nil {
			continue
		}

		for _, item := range items {
			if !looksLikeNews(item.Title, item.URL) {
				continue
			}
			industry, ok := matcher.Match(item.Title)
			if !ok {
				continue
			}
			key := dedupe("industry_news", item.URL)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			summary, content := summarizeAndContent(c.client, item.URL, item.Title)
			events = append(events, model.IntelligenceEvent{
				EventType:    "industry_news",
				IndustryCode: industry.Code,
				IndustryName: industry.Name,
				RegionCode:   "CN",
				RegionName:   "中国",
				Title:        item.Title,
				Summary:      summary,
				Content:      content,
				Importance:   "normal",
				SourceName:   source.Name,
				SourceURL:    item.URL,
				DedupeKey:    key,
				PublishedAt:  coalesceTime(item.PublishedAt),
				CollectedAt:  time.Now(),
			})
			events[len(events)-1] = maybeEnrichEvent(c.settings, events[len(events)-1])
			if len(events) >= 30 {
				break
			}
		}
	}

	return model.CrawlResult{AssetCode: "industry_news", Events: events}, nil
}

func (c realCompanySentimentCollector) Collect() (model.CrawlResult, error) {
	matcher, err := company.NewMatcher(c.settings.KeyCompaniesPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	industries, err := taxonomy.LoadIndustries(c.settings.IndustriesPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	industryNames := make(map[string]string, len(industries))
	for _, item := range industries {
		industryNames[item.Code] = item.Name
	}

	events := make([]model.IntelligenceEvent, 0, 30)
	seen := map[string]struct{}{}
	for _, source := range c.sources {
		items, fetchErr := fetchList(source, c.client)
		if fetchErr != nil {
			continue
		}
		for _, item := range items {
			if !looksLikeNews(item.Title, item.URL) {
				continue
			}
			companyHit, ok := matcher.Match(item.Title)
			if !ok {
				continue
			}
			key := dedupe("company_sentiment", item.URL)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			summary, content := summarizeAndContent(c.client, item.URL, item.Title)
			events = append(events, model.IntelligenceEvent{
				EventType:    "company_sentiment",
				IndustryCode: companyHit.IndustryCode,
				IndustryName: industryNames[companyHit.IndustryCode],
				RegionCode:   "CN",
				RegionName:   "中国",
				CompanyName:  companyHit.Name,
				Title:        item.Title,
				Summary:      summary,
				Content:      content,
				Importance:   "normal",
				Sentiment:    classifySentiment(item.Title),
				SourceName:   source.Name,
				SourceURL:    item.URL,
				DedupeKey:    key,
				PublishedAt:  coalesceTime(item.PublishedAt),
				CollectedAt:  time.Now(),
			})
			events[len(events)-1] = maybeEnrichEvent(c.settings, events[len(events)-1])
			if len(events) >= 30 {
				break
			}
		}
	}

	return model.CrawlResult{AssetCode: "company_sentiment", Events: events}, nil
}

func (c realHeadCompanyUpdatesCollector) Collect() (model.CrawlResult, error) {
	matcher, err := company.NewMatcher(c.settings.KeyCompaniesPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	industries, err := taxonomy.LoadIndustries(c.settings.IndustriesPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	industryNames := make(map[string]string, len(industries))
	for _, item := range industries {
		industryNames[item.Code] = item.Name
	}
	keywordSets, err := taxonomy.LoadKeywords(c.settings.KeywordsPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	updateTerms := companyEventTerms(keywordSets)

	events := make([]model.IntelligenceEvent, 0, 30)
	seen := map[string]struct{}{}
	for _, source := range c.sources {
		items, fetchErr := fetchList(source, c.client)
		if fetchErr != nil {
			continue
		}
		for _, item := range items {
			if !looksLikeNews(item.Title, item.URL) {
				continue
			}
			companyHit, ok := matcher.Match(item.Title)
			if !ok {
				continue
			}
			terms := updateTerms[companyHit.IndustryCode]
			if len(terms) == 0 {
				terms = updateTerms["*"]
			}
			if !containsAny(strings.ToLower(item.Title), terms) {
				continue
			}
			key := dedupe("head_company_updates", item.URL)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			summary, content := summarizeAndContent(c.client, item.URL, item.Title)
			events = append(events, model.IntelligenceEvent{
				EventType:    "company_update",
				IndustryCode: companyHit.IndustryCode,
				IndustryName: industryNames[companyHit.IndustryCode],
				RegionCode:   "CN",
				RegionName:   "中国",
				CompanyName:  companyHit.Name,
				Title:        item.Title,
				Summary:      summary,
				Content:      content,
				Importance:   "high",
				SourceName:   source.Name,
				SourceURL:    item.URL,
				DedupeKey:    key,
				PublishedAt:  coalesceTime(item.PublishedAt),
				CollectedAt:  time.Now(),
			})
			events[len(events)-1] = maybeEnrichEvent(c.settings, events[len(events)-1])
			if len(events) >= 30 {
				break
			}
		}
	}

	return model.CrawlResult{AssetCode: "head_company_updates", Events: events}, nil
}

func (c realFundingMNACollector) Collect() (model.CrawlResult, error) {
	taxonomyMatcher, err := taxonomy.NewMatcher(c.settings.IndustriesPath, c.settings.KeywordsPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	companyMatcher, err := company.NewMatcher(c.settings.KeyCompaniesPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	industries, err := taxonomy.LoadIndustries(c.settings.IndustriesPath)
	if err != nil {
		return model.CrawlResult{}, err
	}
	industryNames := make(map[string]string, len(industries))
	for _, item := range industries {
		industryNames[item.Code] = item.Name
	}

	events := make([]model.IntelligenceEvent, 0, 30)
	seen := map[string]struct{}{}
	for _, source := range c.sources {
		items, fetchErr := fetchList(source, c.client)
		if fetchErr != nil {
			continue
		}
		for _, item := range items {
			if !looksLikeFunding(item.Title) {
				continue
			}

			industryCode := ""
			industryName := ""
			companyName := ""
			if companyHit, ok := companyMatcher.Match(item.Title); ok {
				companyName = companyHit.Name
				industryCode = companyHit.IndustryCode
				industryName = industryNames[industryCode]
			} else if industryHit, ok := taxonomyMatcher.Match(item.Title); ok {
				industryCode = industryHit.Code
				industryName = industryHit.Name
			}

			if industryCode == "" && companyName == "" {
				continue
			}
			key := dedupe("funding_mna", item.URL)
			if _, exists := seen[key]; exists {
				continue
			}
			seen[key] = struct{}{}
			summary, content := summarizeAndContent(c.client, item.URL, item.Title)
			events = append(events, model.IntelligenceEvent{
				EventType:    "funding_mna",
				IndustryCode: industryCode,
				IndustryName: industryName,
				RegionCode:   "CN",
				RegionName:   "中国",
				CompanyName:  companyName,
				Title:        item.Title,
				Summary:      summary,
				Content:      content,
				Importance:   "high",
				SourceName:   source.Name,
				SourceURL:    item.URL,
				DedupeKey:    key,
				PublishedAt:  coalesceTime(item.PublishedAt),
				CollectedAt:  time.Now(),
			})
			events[len(events)-1] = maybeEnrichEvent(c.settings, events[len(events)-1])
			if len(events) >= 30 {
				break
			}
		}
	}
	return model.CrawlResult{AssetCode: "funding_mna", Events: events}, nil
}

func (c realPPICollector) Collect() (model.CrawlResult, error) {
	req, err := http.NewRequest(http.MethodGet, c.listURL, nil)
	if err != nil {
		return model.CrawlResult{}, err
	}
	req.Header.Set("User-Agent", "industry-intel-crawler/0.1")

	resp, err := c.client.Do(req)
	if err != nil {
		return model.CrawlResult{}, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return model.CrawlResult{}, err
	}

	baseURL, _ := url.Parse(c.listURL)
	articleURL := ""
	articleTitle := ""
	doc.Find("a[href]").EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		title := normalizeSpace(selection.Text())
		if !strings.Contains(title, "工业生产者出厂价格") {
			return true
		}
		href, ok := selection.Attr("href")
		if !ok {
			return true
		}
		parsed, parseErr := baseURL.Parse(href)
		if parseErr != nil {
			return true
		}
		articleURL = parsed.String()
		articleTitle = title
		return false
	})

	if articleURL == "" {
		return model.CrawlResult{}, fmt.Errorf("ppi article not found from %s", c.listURL)
	}

	articleReq, err := http.NewRequest(http.MethodGet, articleURL, nil)
	if err != nil {
		return model.CrawlResult{}, err
	}
	articleReq.Header.Set("User-Agent", "industry-intel-crawler/0.1")

	articleResp, err := c.client.Do(articleReq)
	if err != nil {
		return model.CrawlResult{}, err
	}
	defer articleResp.Body.Close()

	articleDoc, err := goquery.NewDocumentFromReader(articleResp.Body)
	if err != nil {
		return model.CrawlResult{}, err
	}

	text := normalizeSpace(articleDoc.Text())
	periodValue := parsePeriodValue(articleTitle)
	publishedAt := parseStatsPubDate(articleDoc)

	indicators := make([]model.IndicatorObservation, 0, 4)
	if value, ok := extractSignedPercent(text, `全国工业生产者出厂价格同比(上涨|下降)([\d.]+)%`); ok {
		indicators = append(indicators, newPPIObservation("industry_ppi_yoy", "工业生产者出厂价格同比", periodValue, value, articleURL, publishedAt))
	}
	if value, ok := extractSignedPercent(text, `全国工业生产者出厂价格.*?环比(上涨|下降)([\d.]+)%`); ok {
		indicators = append(indicators, newPPIObservation("industry_ppi_mom", "工业生产者出厂价格环比", periodValue, value, articleURL, publishedAt))
	}
	if value, ok := extractSignedPercent(text, `工业生产者购进价格同比(上涨|下降)([\d.]+)%`); ok {
		indicators = append(indicators, newPPIObservation("ppi_purchase_yoy", "工业生产者购进价格同比", periodValue, value, articleURL, publishedAt))
	}
	if value, ok := extractSignedPercent(text, `工业生产者购进价格.*?环比(上涨|下降)([\d.]+)%`); ok {
		indicators = append(indicators, newPPIObservation("ppi_purchase_mom", "工业生产者购进价格环比", periodValue, value, articleURL, publishedAt))
	}

	return model.CrawlResult{
		AssetCode:  "industry_ppi",
		Indicators: indicators,
	}, nil
}

type listItem struct {
	Title       string
	URL         string
	PublishedAt time.Time
}

func fetchList(source listSource, client httpFetcher) ([]listItem, error) {
	req, err := http.NewRequest(http.MethodGet, source.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "industry-intel-crawler/0.1")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if source.Kind == "json" || strings.HasSuffix(strings.ToLower(source.URL), ".json") {
		var payload []struct {
			Title         string `json:"TITLE"`
			URL           string `json:"URL"`
			DocRelPubTime string `json:"DOCRELPUBTIME"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
			return nil, err
		}
		items := make([]listItem, 0, len(payload))
		for _, item := range payload {
			items = append(items, listItem{
				Title:       normalizeSpace(item.Title),
				URL:         strings.TrimSpace(item.URL),
				PublishedAt: parseDate(item.DocRelPubTime),
			})
		}
		return items, nil
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	baseURL, _ := url.Parse(source.URL)
	seen := map[string]struct{}{}
	items := make([]listItem, 0, 128)
	doc.Find("a[href]").Each(func(_ int, selection *goquery.Selection) {
		title := normalizeSpace(selection.Text())
		href, ok := selection.Attr("href")
		if !ok || title == "" || len([]rune(title)) < 8 {
			return
		}
		parsed, err := baseURL.Parse(href)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return
		}
		if _, exists := seen[parsed.String()]; exists {
			return
		}
		seen[parsed.String()] = struct{}{}
		items = append(items, listItem{Title: title, URL: parsed.String()})
	})

	return items, nil
}

func normalizeSpace(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

func looksLikePolicy(title, href string) bool {
	joined := strings.ToLower(title + " " + href)
	needles := []string{
		"通知", "意见", "方案", "办法", "规定", "政策", "实施", "指引", "条例", "公示",
		"/zhengce/", "/zcwj/", "/wjfb/",
	}
	for _, needle := range needles {
		if strings.Contains(joined, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func looksLikeNews(title, href string) bool {
	joined := strings.ToLower(title + " " + href)
	blocked := []string{"联系我们", "专题", "图片", "视频", "直播", "更多", "image"}
	for _, needle := range blocked {
		if strings.Contains(joined, strings.ToLower(needle)) {
			return false
		}
	}
	return true
}

func parseDate(value string) time.Time {
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func coalesceTime(value time.Time) time.Time {
	if value.IsZero() {
		return time.Now()
	}
	return value
}

func classifySentiment(title string) string {
	normalized := strings.ToLower(title)
	negative := []string{"下滑", "下降", "亏损", "暴跌", "处罚", "召回", "诉讼", "风险", "减产", "停产"}
	for _, token := range negative {
		if strings.Contains(normalized, token) {
			return "negative"
		}
	}
	positive := []string{"增长", "上涨", "突破", "中标", "签约", "投产", "获批", "融资", "合作", "新高"}
	for _, token := range positive {
		if strings.Contains(normalized, token) {
			return "positive"
		}
	}
	return "neutral"
}

func looksLikeFunding(title string) bool {
	normalized := strings.ToLower(title)
	keywords := []string{
		"融资", "并购", "收购", "重组", "战略投资", "入股", "增资", "投融资", "并购重组",
		"募资", "获投", "领投", "跟投", "并购基金", "票据", "资本",
	}
	return containsAny(normalized, keywords)
}

func companyEventTerms(keywordSets []taxonomy.KeywordSet) map[string][]string {
	result := map[string][]string{}
	general := []string{
		"中标", "签约", "合作", "扩产", "投产", "量产", "收购", "并购", "获批", "发布", "定点", "融资",
		"首发", "交付", "并网", "上市", "启动", "布局", "推出", "落地", "盲订", "开工", "投运",
	}
	result["*"] = general
	for _, item := range keywordSets {
		terms := make([]string, 0, len(item.CompanyEvent)+len(general))
		terms = append(terms, general...)
		for _, term := range item.CompanyEvent {
			terms = append(terms, strings.ToLower(strings.TrimSpace(term)))
		}
		result[item.IndustryCode] = dedupeStrings(terms)
	}
	return result
}

func containsAny(text string, terms []string) bool {
	for _, term := range terms {
		if term != "" && strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func dedupeStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]struct{}{}
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func extractSignedPercent(text, pattern string) (float64, bool) {
	re := regexp.MustCompile(pattern)
	matches := re.FindStringSubmatch(text)
	if len(matches) != 3 {
		return 0, false
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(matches[2]), 64)
	if err != nil {
		return 0, false
	}
	if matches[1] == "下降" {
		value = -value
	}
	return value, true
}

func parsePeriodValue(title string) string {
	re := regexp.MustCompile(`(\d{4})年(\d{1,2})月份`)
	matches := re.FindStringSubmatch(title)
	if len(matches) != 3 {
		return time.Now().Format("2006-01")
	}
	month := matches[2]
	if len(month) == 1 {
		month = "0" + month
	}
	return matches[1] + "-" + month
}

func parseStatsPubDate(doc *goquery.Document) time.Time {
	value, exists := doc.Find(`meta[name="PubDate"]`).Attr("content")
	if !exists {
		return time.Time{}
	}
	parsed, err := time.Parse("2006/01/02 15:04", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func newPPIObservation(code, name, periodValue string, value float64, sourceURL string, collectedAt time.Time) model.IndicatorObservation {
	return model.IndicatorObservation{
		IndicatorCode: code,
		IndicatorName: name,
		IndustryCode:  "all_industries",
		IndustryName:  "全部工业",
		RegionCode:    "CN",
		RegionName:    "中国",
		PeriodType:    "month",
		PeriodValue:   periodValue,
		Value:         value,
		Unit:          "percent",
		SourceName:    "stats_gov_cn_ppi",
		SourceURL:     sourceURL,
		CollectedAt:   coalesceTime(collectedAt),
	}
}

func (mockPolicyCollector) Collect() (model.CrawlResult, error) {
	url := "https://example.com/policy/demo"
	return model.CrawlResult{
		AssetCode: "policy_release",
		Events: []model.IntelligenceEvent{{
			EventType:    "policy",
			IndustryCode: "manufacturing",
			IndustryName: "制造业",
			RegionCode:   "CN-31",
			RegionName:   "上海",
			Title:        "工信领域示例政策发布",
			Summary:      "示例政策，用于验证项目结构和入库逻辑。",
			Importance:   "high",
			SourceName:   "mock_government_portal",
			SourceURL:    url,
			DedupeKey:    dedupe("policy_release", url),
			PublishedAt:  time.Now(),
			CollectedAt:  time.Now(),
		}},
	}, nil
}

func (mockIndustryNewsCollector) Collect() (model.CrawlResult, error) {
	url := "https://example.com/news/demo"
	return model.CrawlResult{
		AssetCode: "industry_news",
		Events: []model.IntelligenceEvent{{
			EventType:    "industry_news",
			IndustryCode: "semiconductor",
			IndustryName: "半导体",
			Title:        "半导体行业新闻示例",
			Summary:      "示例行业新闻，用于验证新闻事件流。",
			Importance:   "normal",
			SourceName:   "mock_media_feed",
			SourceURL:    url,
			DedupeKey:    dedupe("industry_news", url),
			PublishedAt:  time.Now(),
			CollectedAt:  time.Now(),
		}},
	}, nil
}

func (mockCompanySentimentCollector) Collect() (model.CrawlResult, error) {
	url := "https://example.com/company/demo"
	return model.CrawlResult{
		AssetCode: "company_sentiment",
		Events: []model.IntelligenceEvent{{
			EventType:    "company_sentiment",
			IndustryCode: "lithium_battery",
			IndustryName: "锂电",
			CompanyName:  "宁德时代",
			Title:        "宁德时代储能业务增长示例",
			Summary:      "示例企业舆情，用于验证项目结构和入库逻辑。",
			Content:      "示例企业舆情全文：宁德时代储能业务增长，海外项目持续推进，订单表现稳定。",
			Importance:   "normal",
			Sentiment:    "positive",
			SourceName:   "mock_company_feed",
			SourceURL:    url,
			DedupeKey:    dedupe("company_sentiment", url),
			PublishedAt:  time.Now(),
			CollectedAt:  time.Now(),
		}},
	}, nil
}

func (mockHeadCompanyUpdatesCollector) Collect() (model.CrawlResult, error) {
	url := "https://example.com/company-update/demo"
	return model.CrawlResult{
		AssetCode: "head_company_updates",
		Events: []model.IntelligenceEvent{{
			EventType:    "company_update",
			IndustryCode: "ev",
			IndustryName: "新能源汽车",
			CompanyName:  "比亚迪",
			Title:        "比亚迪新车型发布示例",
			Summary:      "示例头部企业动态，用于验证项目结构和入库逻辑。",
			Content:      "示例企业动态全文：比亚迪发布新车型并公布后续交付计划。",
			Importance:   "high",
			SourceName:   "mock_company_update_feed",
			SourceURL:    url,
			DedupeKey:    dedupe("head_company_updates", url),
			PublishedAt:  time.Now(),
			CollectedAt:  time.Now(),
		}},
	}, nil
}

func (mockFundingMNACollector) Collect() (model.CrawlResult, error) {
	url := "https://example.com/funding/demo"
	return model.CrawlResult{
		AssetCode: "funding_mna",
		Events: []model.IntelligenceEvent{{
			EventType:    "funding_mna",
			IndustryCode: "ai",
			IndustryName: "人工智能",
			CompanyName:  "云深处科技",
			Title:        "云深处科技完成近5亿元新融资示例",
			Summary:      "示例融资并购事件，用于验证项目结构和入库逻辑。",
			Content:      "示例融资并购全文：云深处科技完成新融资，资金将用于核心技术和市场拓展。",
			Importance:   "high",
			SourceName:   "mock_funding_feed",
			SourceURL:    url,
			DedupeKey:    dedupe("funding_mna", url),
			PublishedAt:  time.Now(),
			CollectedAt:  time.Now(),
		}},
	}, nil
}

func summarizeAndContent(client httpFetcher, articleURL, fallback string) (string, string) {
	doc, err := fetchDocument(client, articleURL)
	if err != nil {
		return truncateSummary(fallback), ""
	}

	candidates := []string{
		normalizeSpace(doc.Find("article").First().Text()),
		normalizeSpace(doc.Find(".trs_editor_view").First().Text()),
		normalizeSpace(doc.Find(".content").First().Text()),
		normalizeSpace(doc.Find(".article").First().Text()),
		normalizeSpace(doc.Find(".main-aticle").First().Text()),
		normalizeSpace(doc.Find("#detail").First().Text()),
		normalizeSpace(doc.Find(".detail").First().Text()),
		collectParagraphs(doc, "article p"),
		collectParagraphs(doc, ".trs_editor_view p"),
		collectParagraphs(doc, ".content p"),
		collectParagraphs(doc, ".article p"),
		collectParagraphs(doc, ".main-aticle p"),
		collectParagraphs(doc, "#detail p"),
		collectParagraphs(doc, ".detail p"),
		collectParagraphs(doc, "body p"),
		normalizeSpace(doc.Find(`meta[name="description"]`).AttrOr("content", "")),
		normalizeSpace(doc.Find(`meta[name="Description"]`).AttrOr("content", "")),
		normalizeSpace(doc.Find("p").First().Text()),
	}
	content := truncateContent(longestCandidate(candidates, 60))
	if content == "" {
		return truncateSummary(fallback), ""
	}
	return truncateSummary(content), content
}

func fetchDocument(client httpFetcher, rawURL string) (*goquery.Document, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "industry-intel-crawler/0.1")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return goquery.NewDocumentFromReader(resp.Body)
}

func truncateSummary(value string) string {
	const limit = 140
	runes := []rune(normalizeSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "..."
}

func truncateContent(value string) string {
	const limit = 6000
	runes := []rune(normalizeSpace(value))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit]) + "..."
}

func collectParagraphs(doc *goquery.Document, selector string) string {
	parts := make([]string, 0, 32)
	doc.Find(selector).Each(func(_ int, selection *goquery.Selection) {
		text := normalizeSpace(selection.Text())
		if len([]rune(text)) < 8 {
			return
		}
		parts = append(parts, text)
	})
	return normalizeSpace(strings.Join(parts, "\n"))
}

func longestCandidate(candidates []string, minLen int) string {
	longest := ""
	for _, candidate := range candidates {
		candidate = normalizeSpace(candidate)
		if len([]rune(candidate)) < minLen {
			continue
		}
		if len([]rune(candidate)) > len([]rune(longest)) {
			longest = candidate
		}
	}
	return longest
}

func maybeEnrichEvent(cfg config.Settings, event model.IntelligenceEvent) model.IntelligenceEvent {
	client := llm.NewClient(cfg)
	if !client.Enabled() {
		return event
	}
	enriched, err := client.EnrichEvent(context.Background(), event)
	if err != nil {
		return event
	}
	return enriched
}

func (mockPPICollector) Collect() (model.CrawlResult, error) {
	return model.CrawlResult{
		AssetCode: "industry_ppi",
		Indicators: []model.IndicatorObservation{{
			IndicatorCode: "industry_ppi",
			IndicatorName: "行业PPI",
			IndustryCode:  "chemical",
			IndustryName:  "化工",
			RegionCode:    "CN",
			RegionName:    "中国",
			PeriodType:    "month",
			PeriodValue:   "2026-03",
			Value:         101.2,
			Unit:          "index",
			SourceName:    "mock_stats_bureau",
			SourceURL:     "https://example.com/ppi/demo",
			CollectedAt:   time.Now(),
		}},
	}, nil
}

func dedupe(assetCode, sourceURL string) string {
	sum := sha256.Sum256([]byte(assetCode + ":" + sourceURL))
	return hex.EncodeToString(sum[:])
}
