package taxonomy

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type IndustriesFile struct {
	Industries []Industry `yaml:"industries"`
}

type Industry struct {
	Code       string     `yaml:"code"`
	Name       string     `yaml:"name"`
	Level      int        `yaml:"level"`
	ParentCode string     `yaml:"parent_code"`
	Aliases    []string   `yaml:"aliases"`
	Enabled    bool       `yaml:"enabled"`
	Priority   string     `yaml:"priority"`
	Children   []Industry `yaml:"children"`
}

type KeywordsFile struct {
	Keywords []KeywordSet `yaml:"keywords"`
}

type KeywordSet struct {
	IndustryCode string   `yaml:"industry_code"`
	Policy       []string `yaml:"policy"`
	News         []string `yaml:"news"`
	CompanyEvent []string `yaml:"company_event"`
	Indicator    []string `yaml:"indicator"`
}

type Matcher struct {
	byCode      map[string]Industry
	termsByCode map[string][]string
}

func LoadIndustries(path string) ([]Industry, error) {
	var payload IndustriesFile
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}

	var flat []Industry
	for _, industry := range payload.Industries {
		flat = append(flat, flatten(industry)...)
	}
	return flat, nil
}

func LoadKeywords(path string) ([]KeywordSet, error) {
	var payload KeywordsFile
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	return payload.Keywords, nil
}

func NewMatcher(industriesPath, keywordsPath string) (*Matcher, error) {
	industries, err := LoadIndustries(industriesPath)
	if err != nil {
		return nil, err
	}
	keywords, err := LoadKeywords(keywordsPath)
	if err != nil {
		return nil, err
	}

	byCode := make(map[string]Industry, len(industries))
	termsByCode := make(map[string][]string, len(industries))
	for _, industry := range industries {
		if !industry.Enabled {
			continue
		}
		byCode[industry.Code] = industry
		termsByCode[industry.Code] = append(termsByCode[industry.Code], normalizeTerms(industry.Aliases)...)
		termsByCode[industry.Code] = append(termsByCode[industry.Code], strings.ToLower(industry.Name))
	}

	for _, item := range keywords {
		termsByCode[item.IndustryCode] = append(termsByCode[item.IndustryCode], normalizeTerms(item.Policy)...)
		termsByCode[item.IndustryCode] = append(termsByCode[item.IndustryCode], normalizeTerms(item.News)...)
	}

	return &Matcher{
		byCode:      byCode,
		termsByCode: dedupeTermsByCode(termsByCode),
	}, nil
}

func (m *Matcher) Match(text string) (Industry, bool) {
	normalized := strings.ToLower(strings.TrimSpace(text))
	bestScore := 0
	bestCode := ""

	for code, terms := range m.termsByCode {
		score := 0
		for _, term := range terms {
			if term != "" && strings.Contains(normalized, term) {
				score += max(1, len([]rune(term)))
			}
		}
		if score > bestScore {
			bestScore = score
			bestCode = code
		}
	}

	if bestCode == "" {
		return Industry{}, false
	}
	industry, ok := m.byCode[bestCode]
	return industry, ok
}

func flatten(industry Industry) []Industry {
	items := []Industry{industry}
	for _, child := range industry.Children {
		items = append(items, flatten(child)...)
	}
	return items
}

func normalizeTerms(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.ToLower(strings.TrimSpace(value))
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func dedupeTermsByCode(termsByCode map[string][]string) map[string][]string {
	out := make(map[string][]string, len(termsByCode))
	for code, terms := range termsByCode {
		seen := map[string]struct{}{}
		for _, term := range terms {
			if _, ok := seen[term]; ok {
				continue
			}
			seen[term] = struct{}{}
			out[code] = append(out[code], term)
		}
	}
	return out
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
