package repository

import (
	"github.com/tigerowo/infinite-canvas/config"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestStandbyRequiresExistingSQLite(t *testing.T) {
	t.Setenv("ROLLOUT_ACTIVE_FILE", filepath.Join(t.TempDir(), "active"))
	original := config.Cfg
	t.Cleanup(func() { config.Cfg = original; db = nil; dbErr = nil; dbOnce = sync.Once{} })
	config.Cfg.StorageDriver = "sqlite"
	config.Cfg.DatabaseDSN = filepath.Join(t.TempDir(), "canvas.db")
	if _, err := DB(); err == nil {
		t.Fatal("created a new database")
	}
	if _, err := os.Stat(config.Cfg.DatabaseDSN); !os.IsNotExist(err) {
		t.Fatal("created database file")
	}
}
