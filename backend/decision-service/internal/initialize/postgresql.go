package initialize

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"go.uber.org/zap"
)

// initConnection creates a single database connection with specified settings
func initConnection(cfg setting.Config, isWrite bool, logger *zap.Logger) (*sql.DB, error) {
	var user, pass, host, port, dbName, ssl string
	var maxIdle, maxOpen int

	if isWrite {
		user = cfg.WriteDBUser
		pass = cfg.WriteDBPass
		host = cfg.WriteDBHost
		port = cfg.WriteDBPort
		dbName = cfg.WriteDBName
		ssl = cfg.WriteDBSSL
		maxIdle = cfg.DBWriteMaxIdleConns
		if maxIdle == 0 {
			maxIdle = 20 // Increased from 10
		}
		maxOpen = cfg.DBWriteMaxOpenConns
		if maxOpen == 0 {
			maxOpen = 100 // Increased from 50
		}
	} else {
		// Use read DB credentials, fallback to write DB credentials if not configured
		user = cfg.ReadDBUser
		if user == "" {
			user = cfg.WriteDBUser
		}
		pass = cfg.ReadDBPass
		if pass == "" {
			pass = cfg.WriteDBPass
		}
		host = cfg.ReadDBHost
		if host == "" {
			host = cfg.WriteDBHost
		}
		port = cfg.ReadDBPort
		if port == "" {
			port = cfg.WriteDBPort
		}
		dbName = cfg.ReadDBName
		if dbName == "" {
			dbName = cfg.WriteDBName
		}
		ssl = cfg.ReadDBSSL
		if ssl == "" {
			ssl = cfg.WriteDBSSL
		}
		maxIdle = cfg.DBReadMaxIdleConns
		if maxIdle == 0 {
			maxIdle = 20 // Increased from 10
		}
		maxOpen = cfg.DBReadMaxOpenConns
		if maxOpen == 0 {
			maxOpen = 200 // Increased from 100
		}
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%v/%s?sslmode=%s",
		user, pass, host, port, dbName, ssl)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Configure connection pool
	db.SetMaxIdleConns(maxIdle)
	db.SetMaxOpenConns(maxOpen)
	db.SetConnMaxLifetime(45*time.Minute)
	db.SetConnMaxIdleTime(10*time.Minute)

	if isWrite {
		logger.Info("Write database connection established successfully.")
	} else {
		logger.Info("Read database connection established successfully.")
	}

	return db, nil
}

// InitDB initializes both write and read database connections
func InitDB(cfg setting.Config, logger *zap.Logger) (*setting.DatabaseClients, error) {
	// Initialize write database
	writeDB, err := initConnection(cfg, true, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize write database: %w", err)
	}

	// Initialize read database
	readDB, err := initConnection(cfg, false, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize read database: %w", err)
	}

	return &setting.DatabaseClients{
		WriteDB: writeDB,
		ReadDB:  readDB,
	}, nil
}

// CloseDB closes both write and read database connections
func CloseDB(d *setting.DatabaseClients) error {
	if d == nil {
		return nil
	}

	var errs []error

	if d.WriteDB != nil {
		if err := d.WriteDB.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close write database: %w", err))
		}
	}

	if d.ReadDB != nil && d.ReadDB != d.WriteDB {
		if err := d.ReadDB.Close(); err != nil {
			errs = append(errs, fmt.Errorf("failed to close read database: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("failed to close databases: %v", errs)
	}

	return nil
}