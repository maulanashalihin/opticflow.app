package services

import (
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// TenantDBManager manages per-tenant SQLite database connections
type TenantDBManager struct {
	connections map[string]*tenantConn
	mu          sync.RWMutex
	idleTimeout time.Duration
}

type tenantConn struct {
	db       *sql.DB
	lastUsed time.Time
}

// NewTenantDBManager creates a new tenant DB manager
func NewTenantDBManager() *TenantDBManager {
	return &TenantDBManager{
		connections: make(map[string]*tenantConn),
		idleTimeout: 5 * time.Minute,
	}
}

// GetDB returns a database connection for the specified tenant slug
// Creates a new connection if one doesn't exist, or returns existing connection
func (m *TenantDBManager) GetDB(slug string) (*sql.DB, error) {
	// Check for existing connection
	m.mu.RLock()
	conn, exists := m.connections[slug]
	m.mu.RUnlock()

	if exists {
		// Update last used time
		m.mu.Lock()
		conn.lastUsed = time.Now()
		m.mu.Unlock()
		return conn.db, nil
	}

	// Open new connection
	dbPath := fmt.Sprintf("./data/tenants/%s.db", slug)
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open tenant DB: %w", err)
	}

	// Configure connection pool (same as main.go)
	db.SetMaxOpenConns(15)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Apply SQLite optimizations
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set WAL mode: %w", err)
	}

	if _, err := db.Exec("PRAGMA synchronous = NORMAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set synchronous: %w", err)
	}

	if _, err := db.Exec("PRAGMA cache_size = -16000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set cache size: %w", err)
	}

	if _, err := db.Exec("PRAGMA mmap_size = 268435456"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set mmap size: %w", err)
	}

	if _, err := db.Exec("PRAGMA temp_store = MEMORY"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set temp store: %w", err)
	}

	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to set busy timeout: %w", err)
	}

	// Store connection
	m.mu.Lock()
	m.connections[slug] = &tenantConn{
		db:       db,
		lastUsed: time.Now(),
	}
	m.mu.Unlock()

	return db, nil
}

// CloseIdle closes connections that have been idle longer than the timeout
func (m *TenantDBManager) CloseIdle() {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	for slug, conn := range m.connections {
		if now.Sub(conn.lastUsed) > m.idleTimeout {
			conn.db.Close()
			delete(m.connections, slug)
		}
	}
}

// CloseAll closes all tenant connections
func (m *TenantDBManager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for slug, conn := range m.connections {
		conn.db.Close()
		delete(m.connections, slug)
	}
}

// GetConnectionCount returns the number of active connections
func (m *TenantDBManager) GetConnectionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.connections)
}
