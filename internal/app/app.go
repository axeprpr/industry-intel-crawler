package app

import (
	"errors"
	"fmt"
	"net/http"

	"industry-intel-crawler/internal/api"
	"industry-intel-crawler/internal/catalog"
	"industry-intel-crawler/internal/collector"
	"industry-intel-crawler/internal/config"
	"industry-intel-crawler/internal/scheduler"
	"industry-intel-crawler/internal/storage"
)

func Run(args []string) error {
	if len(args) == 0 {
		return usage()
	}

	cfg := config.Load()
	store, err := storage.Open(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer store.Close()

	switch args[0] {
	case "show-assets":
		return showAssets(cfg.AssetCatalogPath)
	case "init-db":
		return store.InitDB()
	case "run-once":
		if len(args) < 2 {
			return errors.New("missing asset code")
		}
		return runOnce(store, args[1])
	case "run-scheduler":
		if err := store.InitDB(); err != nil {
			return err
		}
		return scheduler.Start(store, cfg)
	case "serve":
		if err := store.InitDB(); err != nil {
			return err
		}
		return serve(cfg, store)
	case "seed-demo":
		if err := store.InitDB(); err != nil {
			return err
		}
		return seedDemo(store)
	default:
		return usage()
	}
}

func showAssets(path string) error {
	cat, err := catalog.Load(path)
	if err != nil {
		return err
	}
	for _, asset := range cat.Assets {
		fmt.Printf("%s | %s | %s | %s | %s\n", asset.Code, asset.Name, asset.Priority, asset.UpdateFrequency, asset.StorageModel)
	}
	return nil
}

func runOnce(store *storage.Store, assetCode string) error {
	registry := collector.Registry(config.Load())
	currentCollector, ok := registry[assetCode]
	if !ok {
		return fmt.Errorf("unknown asset code: %s", assetCode)
	}
	if err := store.InitDB(); err != nil {
		return err
	}
	result, err := currentCollector.Collect()
	if err != nil {
		return err
	}
	count, err := store.Persist(result)
	if err != nil {
		return err
	}
	fmt.Printf("asset=%s records=%d\n", assetCode, count)
	return nil
}

func usage() error {
	return errors.New("usage: industry-intel <show-assets|init-db|run-once <asset_code>|run-scheduler|serve|seed-demo>")
}

func serve(cfg config.Settings, store *storage.Store) error {
	server := api.NewServer(cfg, store)
	fmt.Printf("http server listening on %s\n", cfg.HTTPAddr)
	return http.ListenAndServe(cfg.HTTPAddr, server.Handler())
}

func seedDemo(store *storage.Store) error {
	registry := collector.DemoRegistry()
	for assetCode, currentCollector := range registry {
		result, err := currentCollector.Collect()
		if err != nil {
			return fmt.Errorf("seed %s: %w", assetCode, err)
		}
		count, err := store.Persist(result)
		if err != nil {
			return fmt.Errorf("persist %s: %w", assetCode, err)
		}
		fmt.Printf("seeded asset=%s records=%d\n", assetCode, count)
	}
	return nil
}
