package catalog

import (
	"os"

	"gopkg.in/yaml.v3"

	"industry-intel-crawler/internal/model"
)

func Load(path string) (model.AssetCatalog, error) {
	var out model.AssetCatalog
	raw, err := os.ReadFile(path)
	if err != nil {
		return out, err
	}
	err = yaml.Unmarshal(raw, &out)
	return out, err
}
