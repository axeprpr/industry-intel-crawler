package company

import (
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type File struct {
	Companies []IndustryCompanies `yaml:"companies"`
}

type IndustryCompanies struct {
	IndustryCode string        `yaml:"industry_code"`
	Companies    []CompanyItem `yaml:"companies"`
}

type CompanyItem struct {
	Name         string   `yaml:"name"`
	Aliases      []string `yaml:"aliases"`
	Ticker       string   `yaml:"ticker"`
	IsKeyCompany bool     `yaml:"is_key_company"`
}

type MatchedCompany struct {
	Name         string
	IndustryCode string
}

type Matcher struct {
	terms []term
}

type term struct {
	token        string
	name         string
	industryCode string
}

func Load(path string) ([]IndustryCompanies, error) {
	var payload File
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	return payload.Companies, nil
}

func NewMatcher(path string) (*Matcher, error) {
	industries, err := Load(path)
	if err != nil {
		return nil, err
	}
	terms := make([]term, 0, 256)
	seen := map[string]struct{}{}
	for _, group := range industries {
		for _, item := range group.Companies {
			if !item.IsKeyCompany {
				continue
			}
			candidates := append([]string{item.Name}, item.Aliases...)
			for _, candidate := range candidates {
				token := strings.ToLower(strings.TrimSpace(candidate))
				if token == "" {
					continue
				}
				key := group.IndustryCode + "::" + item.Name + "::" + token
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
				terms = append(terms, term{
					token:        token,
					name:         item.Name,
					industryCode: group.IndustryCode,
				})
			}
		}
	}
	return &Matcher{terms: terms}, nil
}

func (m *Matcher) Match(text string) (MatchedCompany, bool) {
	normalized := strings.ToLower(strings.TrimSpace(text))
	best := MatchedCompany{}
	bestLen := 0
	for _, candidate := range m.terms {
		if strings.Contains(normalized, candidate.token) && len([]rune(candidate.token)) > bestLen {
			best = MatchedCompany{Name: candidate.name, IndustryCode: candidate.industryCode}
			bestLen = len([]rune(candidate.token))
		}
	}
	if bestLen == 0 {
		return MatchedCompany{}, false
	}
	return best, true
}
