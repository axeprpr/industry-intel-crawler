package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"industry-intel-crawler/internal/collector"
	"industry-intel-crawler/internal/config"
	"industry-intel-crawler/internal/model"
	"industry-intel-crawler/internal/storage"
)

func TestDashboardEndpoints(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := storage.Open("sqlite:///" + filepath.Join(tmpDir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	if err := store.InitDB(); err != nil {
		t.Fatal(err)
	}

	for assetCode, currentCollector := range collector.DemoRegistry() {
		result, collectErr := currentCollector.Collect()
		if collectErr != nil {
			t.Fatalf("collect %s: %v", assetCode, collectErr)
		}
		if _, persistErr := store.Persist(result); persistErr != nil {
			t.Fatalf("persist %s: %v", assetCode, persistErr)
		}
	}

	cfg := config.Settings{
		AssetCatalogPath: filepath.Join("..", "..", "config", "data_assets.yaml"),
	}
	server := NewServer(cfg, store)
	server.collectors = collector.DemoRegistry()
	handler := server.Handler()

	t.Run("summary", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/dashboard/summary", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
		}

		var payload model.DashboardSummary
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}

		if payload.TotalAssets == 0 {
			t.Fatal("expected total assets to be populated")
		}
		if payload.TotalEvents == 0 {
			t.Fatal("expected total events to be populated")
		}
	})

	t.Run("feed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/dashboard/feed?limit=2", nil)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
		}

		var items []model.FeedItem
		if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
			t.Fatal(err)
		}

		if len(items) == 0 {
			t.Fatal("expected feed items to be populated")
		}
	})

	t.Run("run task", func(t *testing.T) {
		body := bytes.NewBufferString(`{"assetCode":"industry_ppi"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/tasks/run", body)
		rec := httptest.NewRecorder()

		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%s", rec.Code, rec.Body.String())
		}

		var payload model.TaskRunResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}

		if payload.AssetCode != "industry_ppi" {
			t.Fatalf("unexpected asset code: %s", payload.AssetCode)
		}
		if payload.Status != "success" {
			t.Fatalf("unexpected status: %s", payload.Status)
		}
		if payload.Records == 0 {
			t.Fatal("expected non-zero records")
		}
	})
}
