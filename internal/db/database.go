package db

import (
	"fmt"
	"path/filepath"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Database handles all database operations
type Database struct {
	db *gorm.DB
}

// Config holds database configuration
type Config struct {
	Path string // Path to SQLite database file
}

// New creates a new database instance
func New(cfg Config) (*Database, error) {
	// Ensure directory exists
	dbPath := filepath.Dir(cfg.Path)
	if dbPath != "." && dbPath != "" {
		// Note: In production, you'd want to create the directory if it doesn't exist
	}

	// Open database
	db, err := gorm.Open(sqlite.Open(cfg.Path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Auto migrate schema
	if err := db.AutoMigrate(&Forward{}, &ForwardStatus{}); err != nil {
		return nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	return &Database{db: db}, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	sqlDB, err := d.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// CreateForward creates a new forward rule
func (d *Database) CreateForward(forward *Forward) error {
	return d.db.Create(forward).Error
}

// GetForward retrieves a forward by ID
func (d *Database) GetForward(id string) (*Forward, error) {
	var forward Forward
	err := d.db.Where("id = ?", id).First(&forward).Error
	if err != nil {
		return nil, err
	}
	return &forward, nil
}

// ListForwards lists all forwards
func (d *Database) ListForwards() ([]Forward, error) {
	var forwards []Forward
	err := d.db.Find(&forwards).Error
	return forwards, err
}

// UpdateForward updates a forward
func (d *Database) UpdateForward(forward *Forward) error {
	return d.db.Save(forward).Error
}

// DeleteForward deletes a forward
func (d *Database) DeleteForward(id string) error {
	return d.db.Delete(&Forward{}, "id = ?", id).Error
}

// CreateOrUpdateStatus creates or updates forward status
func (d *Database) CreateOrUpdateStatus(status *ForwardStatus) error {
	return d.db.Save(status).Error
}

// GetStatus retrieves the current status of a forward
func (d *Database) GetStatus(forwardID string) (*ForwardStatus, error) {
	var status ForwardStatus
	err := d.db.Where("forward_id = ?", forwardID).First(&status).Error
	if err != nil {
		return nil, err
	}
	return &status, nil
}

// ListStatuses lists all forward statuses
func (d *Database) ListStatuses() ([]ForwardStatus, error) {
	var statuses []ForwardStatus
	err := d.db.Find(&statuses).Error
	return statuses, err
}

// DeleteStatus deletes a forward status
func (d *Database) DeleteStatus(forwardID string) error {
	return d.db.Delete(&ForwardStatus{}, "forward_id = ?", forwardID).Error
}

// CleanStatuses removes all status records
func (d *Database) CleanStatuses() error {
	return d.db.Exec("DELETE FROM forward_status").Error
}

// Transaction executes the given function in a database transaction
func (d *Database) Transaction(fn func(tx *gorm.DB) error) error {
	return d.db.Transaction(fn)
}
