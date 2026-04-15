package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/pressly/goose/v3"
)

type TenantMigrator struct {
	tenantDBMgr *TenantDBManager
}

func NewTenantMigrator(tenantDBMgr *TenantDBManager) *TenantMigrator {
	return &TenantMigrator{tenantDBMgr: tenantDBMgr}
}

func (m *TenantMigrator) MigrateAllTenants() error {
	tenantDir := "./data/tenants"

	files, err := os.ReadDir(tenantDir)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	errorChan := make(chan error, len(files))
	successCount := 0
	failCount := 0
	countMu := sync.Mutex{}

	for _, file := range files {
		if filepath.Ext(file.Name()) != ".db" {
			continue
		}

		wg.Add(1)
		go func(fileName string) {
			defer wg.Done()

			slug := fileName[0 : len(fileName)-3]
			dbPath := filepath.Join(tenantDir, fileName)

			if _, err := os.Stat(dbPath); os.IsNotExist(err) {
				return
			}

			db, err := m.tenantDBMgr.GetDB(slug)
			if err != nil {
				log.Printf("❌ [%s] Failed to open DB: %v\n", slug, err)
				countMu.Lock()
				failCount++
				countMu.Unlock()
				errorChan <- fmt.Errorf("tenant %s: %w", slug, err)
				return
			}

			if err := goose.Up(db, "./migrations/tenants"); err != nil {
				log.Printf("❌ [%s] Migration failed: %v\n", slug, err)
				countMu.Lock()
				failCount++
				countMu.Unlock()
				errorChan <- fmt.Errorf("tenant %s migration: %w", slug, err)
				return
			}

			log.Printf("✅ [%s] Migration successful\n", slug)
			countMu.Lock()
			successCount++
			countMu.Unlock()
		}(file.Name())
	}

	wg.Wait()
	close(errorChan)

	log.Printf("📊 Migration Summary: %d successful, %d failed\n", successCount, failCount)

	var hasErrors bool
	for err := range errorChan {
		if err != nil {
			hasErrors = true
			log.Printf("   Error: %v\n", err)
		}
	}

	if hasErrors {
		return fmt.Errorf("some tenant migrations failed (%d failures)", failCount)
	}

	return nil
}

func (m *TenantMigrator) MigrateSingleTenant(slug string) error {
	db, err := m.tenantDBMgr.GetDB(slug)
	if err != nil {
		return err
	}

	if err := goose.Up(db, "./migrations/tenants"); err != nil {
		return err
	}

	log.Printf("✅ [%s] Migration successful\n", slug)
	return nil
}
