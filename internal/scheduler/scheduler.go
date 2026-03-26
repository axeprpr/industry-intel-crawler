package scheduler

import (
	"fmt"

	"github.com/robfig/cron/v3"

	"industry-intel-crawler/internal/collector"
	"industry-intel-crawler/internal/config"
	"industry-intel-crawler/internal/storage"
)

var DefaultJobs = map[string]string{
	"policy_release": "0 7 * * *",
	"industry_news":  "15 7 * * *",
	"industry_ppi":   "0 9 5 * *",
}

func Start(store *storage.Store, cfg config.Settings) error {
	registry := collector.Registry(cfg)
	c := cron.New()

	for assetCode, spec := range DefaultJobs {
		currentAsset := assetCode
		currentCollector := registry[assetCode]
		_, err := c.AddFunc(spec, func() {
			result, runErr := currentCollector.Collect()
			if runErr != nil {
				fmt.Printf("collect failed: %s: %v\n", currentAsset, runErr)
				return
			}
			count, persistErr := store.Persist(result)
			if persistErr != nil {
				fmt.Printf("persist failed: %s: %v\n", currentAsset, persistErr)
				return
			}
			fmt.Printf("scheduled run completed: %s records=%d\n", currentAsset, count)
		})
		if err != nil {
			return err
		}
	}

	c.Start()
	select {}
}
