package config

import (
	"os"
	"path/filepath"
)

type Settings struct {
	AppEnv           string
	DatabaseURL      string
	DefaultRegion    string
	LogLevel         string
	AssetCatalogPath string
	IndustriesPath   string
	KeywordsPath     string
	KeyCompaniesPath string
	HTTPAddr         string
	OpenAIAPIKey     string
	OpenAIBaseURL    string
	OpenAIModel      string
	OpenAIReasoning  string
	FrontendDistPath string
}

func Load() Settings {
	root := projectRoot()
	return Settings{
		AppEnv:           getenv("APP_ENV", "dev"),
		DatabaseURL:      getenv("DATABASE_URL", "sqlite:///data/industry_intel.db"),
		DefaultRegion:    getenv("DEFAULT_REGION", "CN"),
		LogLevel:         getenv("LOG_LEVEL", "INFO"),
		AssetCatalogPath: getenv("ASSET_CATALOG_PATH", filepath.Join(root, "config", "data_assets.yaml")),
		IndustriesPath:   getenv("INDUSTRIES_PATH", filepath.Join(root, "config", "industries.yaml")),
		KeywordsPath:     getenv("KEYWORDS_PATH", filepath.Join(root, "config", "keywords.yaml")),
		KeyCompaniesPath: getenv("KEY_COMPANIES_PATH", filepath.Join(root, "config", "key_companies.yaml")),
		HTTPAddr:         getenv("HTTP_ADDR", ":8080"),
		OpenAIAPIKey:     getenvAny([]string{"OPENAI_API_KEY", "MODEL_API_KEY"}, ""),
		OpenAIBaseURL:    getenvAny([]string{"OPENAI_BASE_URL", "MODEL_BASE_URL"}, "https://api.openai.com/v1"),
		OpenAIModel:      getenvAny([]string{"OPENAI_MODEL", "MODEL_NAME"}, "gpt-5-mini"),
		OpenAIReasoning:  getenvAny([]string{"OPENAI_REASONING_EFFORT", "MODEL_REASONING_EFFORT"}, "low"),
		FrontendDistPath: getenv("FRONTEND_DIST_PATH", filepath.Join(root, "web", "dist")),
	}
}

func projectRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getenvAny(keys []string, fallback string) string {
	for _, key := range keys {
		if value := os.Getenv(key); value != "" {
			return value
		}
	}
	return fallback
}
