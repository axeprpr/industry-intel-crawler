package collector

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"industry-intel-crawler/internal/config"
)

func TestRealIndustryNewsCollectorCollect(t *testing.T) {
	client := fakeHTTPClient{
		bodies: map[string]string{
			"https://example.com/news": `
<html><body>
  <a href="/article/1">AI引擎焕新家电</a>
  <a href="/article/2">我国大型固态储氢设备实现充氢状态海上出口运输</a>
  <a href="/article/3">联系我们</a>
</body></html>
`,
			"https://example.com/article/1": `<html><body><article>AI引擎焕新家电，推动家电行业向智能化升级，企业持续加大投入。</article></body></html>`,
			"https://example.com/article/2": `<html><body><article>我国大型固态储氢设备实现海上出口运输，氢能产业链商业化继续推进。</article></body></html>`,
		},
	}

	cfg := config.Settings{
		IndustriesPath: filepath.Join("..", "..", "config", "industries.yaml"),
		KeywordsPath:   filepath.Join("..", "..", "config", "keywords.yaml"),
	}

	c := realIndustryNewsCollector{
		settings: cfg,
		client:   client,
		sources:  []listSource{{Name: "test_news", URL: "https://example.com/news"}},
	}

	result, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) < 2 {
		t.Fatalf("expected >=2 events, got %d", len(result.Events))
	}
}

func TestRealPolicyCollectorCollect(t *testing.T) {
	client := fakeHTTPClient{
		bodies: map[string]string{
			"https://example.com/policy": `
<html><body>
  <a href="/zhengce/2026-03/01/content_1.htm">关于促进光伏产业高质量发展的实施意见</a>
  <a href="/zhengce/2026-03/01/content_2.htm">工业机器人应用推进方案</a>
</body></html>
`,
			"https://example.com/zhengce/2026-03/01/content_1.htm": `<html><body><div class="trs_editor_view">提出支持光伏产业高质量发展，完善制造、应用与消纳协同机制。</div></body></html>`,
			"https://example.com/zhengce/2026-03/01/content_2.htm": `<html><body><div class="trs_editor_view">推动工业机器人规模化应用，促进先进制造业升级。</div></body></html>`,
		},
	}

	cfg := config.Settings{
		IndustriesPath: filepath.Join("..", "..", "config", "industries.yaml"),
		KeywordsPath:   filepath.Join("..", "..", "config", "keywords.yaml"),
	}

	c := realPolicyCollector{
		settings: cfg,
		client:   client,
		sources:  []listSource{{Name: "test_policy", URL: "https://example.com/policy"}},
	}

	result, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) == 0 {
		t.Fatal("expected policy events")
	}
}

func TestRealPPICollectorCollect(t *testing.T) {
	client := fakeHTTPClient{
		bodies: map[string]string{
			"https://example.com/stats": `
<html><body>
  <a href="./202603/t20260309_1962729.html">2026年2月份工业生产者出厂价格同比降幅收窄 环比继续上涨</a>
</body></html>
`,
			"https://example.com/202603/t20260309_1962729.html": `
<html><head><meta name="PubDate" content="2026/03/09 09:30"></head><body>
  <div class="trs_editor_view">
    2026年2月份，全国工业生产者出厂价格同比下降0.9%，降幅比上月收窄0.5个百分点；环比上涨0.4%，涨幅与上月相同。
    工业生产者购进价格同比下降0.7%，降幅比上月收窄0.7个百分点；环比上涨0.7%，涨幅比上月扩大0.2个百分点。
  </div>
</body></html>
`,
		},
	}

	c := realPPICollector{
		client:  client,
		listURL: "https://example.com/stats",
	}

	result, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Indicators) != 4 {
		t.Fatalf("expected 4 indicators, got %d", len(result.Indicators))
	}
}

func TestRealCompanySentimentCollectorCollect(t *testing.T) {
	client := fakeHTTPClient{
		bodies: map[string]string{
			"https://example.com/company-news": `
<html><body>
  <a href="/article/1">宁德时代储能业务增长带动业绩改善</a>
  <a href="/article/2">比亚迪新车型发布</a>
  <a href="/article/3">联系我们</a>
</body></html>
`,
			"https://example.com/article/1": `<html><body><article>宁德时代储能业务增长带动业绩改善，海外项目持续推进。</article></body></html>`,
			"https://example.com/article/2": `<html><body><article>比亚迪发布新车型，进一步加码新能源汽车市场布局。</article></body></html>`,
		},
	}

	cfg := config.Settings{
		IndustriesPath:   filepath.Join("..", "..", "config", "industries.yaml"),
		KeywordsPath:     filepath.Join("..", "..", "config", "keywords.yaml"),
		KeyCompaniesPath: filepath.Join("..", "..", "config", "key_companies.yaml"),
	}

	c := realCompanySentimentCollector{
		settings: cfg,
		client:   client,
		sources:  []listSource{{Name: "test_company", URL: "https://example.com/company-news"}},
	}

	result, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) != 2 {
		t.Fatalf("expected 2 company sentiment events, got %d", len(result.Events))
	}
}

func TestRealHeadCompanyUpdatesCollectorCollect(t *testing.T) {
	client := fakeHTTPClient{
		bodies: map[string]string{
			"https://example.com/company-updates": `
<html><body>
  <a href="/article/1">宁德时代储能项目签约落地</a>
  <a href="/article/2">比亚迪新车型发布</a>
  <a href="/article/3">宁德时代出席论坛活动</a>
</body></html>
`,
			"https://example.com/article/1": `<html><body><article>宁德时代储能项目签约落地，预计年内启动建设。</article></body></html>`,
			"https://example.com/article/2": `<html><body><article>比亚迪发布新车型，继续完善产品矩阵。</article></body></html>`,
			"https://example.com/article/3": `<html><body><article>宁德时代出席论坛活动，介绍行业趋势。</article></body></html>`,
		},
	}

	cfg := config.Settings{
		IndustriesPath:   filepath.Join("..", "..", "config", "industries.yaml"),
		KeywordsPath:     filepath.Join("..", "..", "config", "keywords.yaml"),
		KeyCompaniesPath: filepath.Join("..", "..", "config", "key_companies.yaml"),
	}

	c := realHeadCompanyUpdatesCollector{
		settings: cfg,
		client:   client,
		sources:  []listSource{{Name: "test_updates", URL: "https://example.com/company-updates"}},
	}

	result, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) != 2 {
		t.Fatalf("expected 2 company update events, got %d", len(result.Events))
	}
}

func TestRealFundingMNACollectorCollect(t *testing.T) {
	client := fakeHTTPClient{
		bodies: map[string]string{
			"https://example.com/funding-news": `
<html><body>
  <a href="/article/1">宁德时代参与储能项目战略投资</a>
  <a href="/article/2">半导体企业完成新一轮融资</a>
  <a href="/article/3">某公司发布新品</a>
</body></html>
`,
			"https://example.com/article/1": `<html><body><article>宁德时代参与储能项目战略投资，推动产业协同发展。</article></body></html>`,
			"https://example.com/article/2": `<html><body><article>半导体企业完成新一轮融资，用于晶圆制造产线扩建。</article></body></html>`,
			"https://example.com/article/3": `<html><body><article>某公司发布新品。</article></body></html>`,
		},
	}

	cfg := config.Settings{
		IndustriesPath:   filepath.Join("..", "..", "config", "industries.yaml"),
		KeywordsPath:     filepath.Join("..", "..", "config", "keywords.yaml"),
		KeyCompaniesPath: filepath.Join("..", "..", "config", "key_companies.yaml"),
	}

	c := realFundingMNACollector{
		settings: cfg,
		client:   client,
		sources:  []listSource{{Name: "test_funding", URL: "https://example.com/funding-news"}},
	}

	result, err := c.Collect()
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) != 2 {
		t.Fatalf("expected 2 funding events, got %d", len(result.Events))
	}
}

type fakeHTTPClient struct {
	bodies map[string]string
}

func (f fakeHTTPClient) Do(req *http.Request) (*http.Response, error) {
	body := f.bodies[req.URL.String()]
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}, nil
}
