// internal/db/manager.go
package db

import (
	"fmt"
	"go-multidb-app/internal/models"
	"os"
	"sync"

	"gopkg.in/yaml.v2"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type TenantsConfig struct {
	Tenants map[string]string `yaml:"tenants"`
}

type DBManager struct {
	mu  sync.RWMutex
	dbs map[string]*gorm.DB
}

// NewDBManager creates and initializes database connections for all tenants from a config file.
func NewDBManager(configFile string) (*DBManager, error) {
	config, err := loadConfig(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load tenants config: %w", err)
	}

	manager := &DBManager{
		dbs: make(map[string]*gorm.DB),
	}

	for id, dsn := range config.Tenants {
		db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
		if err != nil {
			return nil, fmt.Errorf("failed to connect to tenant %s db: %w", id, err)
		}
		manager.dbs[id] = db
		fmt.Printf("Initialized database for tenant: %s\n", id)
	}

	return manager, nil
}

// GetDB retrieves the database connection for a specific tenant.
func (m *DBManager) GetDB(tenantID string) (*gorm.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	db, ok := m.dbs[tenantID]
	if !ok {
		return nil, fmt.Errorf("tenant '%s' not found", tenantID)
	}
	return db, nil
}

// AutoMigrateAll runs GORM's AutoMigrate for all tenant databases.
func (m *DBManager) AutoMigrateAll() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for id, db := range m.dbs {
		err := db.AutoMigrate(&models.User{})
		if err != nil {
			return fmt.Errorf("failed to auto-migrate for tenant %s: %w", id, err)
		}
		fmt.Printf("Auto-migrated tables for tenant: %s\n", id)
	}
	return nil
}

// loadConfig reads the tenant DSNs from the YAML file.
func loadConfig(path string) (*TenantsConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config TenantsConfig
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}
	return &config, nil
}
