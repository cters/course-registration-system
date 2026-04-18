package initialize

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"go.uber.org/zap"
)

// initConnection creates a single database connection with specified settings
func initConnection(cfg setting.Config, isWrite bool, logger *zap.Logger) (*sql.DB, error) {
	var host string
	var port string
	if isWrite {
		host = cfg.WriteDBHost
		port = cfg.WriteDBPort
	} else {
		host = cfg.ReadDBHost
		port = cfg.ReadDBPort
		if host == "" {
			host = cfg.WriteDBHost
			port = cfg.WriteDBPort
		}
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%v/%s?sslmode=%s&default_query_exec_mode=simple_protocol",
		cfg.WriteDBUser, cfg.WriteDBPass, host, port, cfg.WriteDBName, cfg.WriteDBSSL)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Cấu hình connection pool dựa trên loại connection
	if isWrite {
		db.SetMaxIdleConns(cfg.DBWriteMaxOpenConns)    // Match MaxOpenConns
		db.SetMaxOpenConns(cfg.DBWriteMaxOpenConns)
	} else {
		db.SetMaxIdleConns(cfg.DBReadMaxOpenConns)     // Match MaxOpenConns
		db.SetMaxOpenConns(cfg.DBReadMaxOpenConns)
	}
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(0) // Never close idle connections

	connectionType := "read"
	if isWrite {
		connectionType = "write"
	}
	logger.Debug(fmt.Sprintf("%s database connection established", connectionType),
		zap.String("host", host))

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