package initialize

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	"go.uber.org/zap"
)

type DatabaseClients struct {
	WriteDB *sql.DB
	ReadDB  *sql.DB
}

// initConnection tạo kết nối đơn lẻ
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

// Close đóng tất cả connections
func (d *DatabaseClients) Close() error {
	var errs []error
	
	if d.WriteDB != nil {
		if err := d.WriteDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	
	if d.ReadDB != nil {
		if err := d.ReadDB.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	
	if len(errs) > 0 {
		return fmt.Errorf("errors closing database connections: %v", errs)
	}
	return nil
}

// InitDB khởi tạo kết nối đến PostgreSQL và trả về SQL DB instance
func InitDB(cfg setting.Config, logger *zap.Logger) (*DatabaseClients, error) {
	clients := &DatabaseClients{}
	var err error

	// Init write connection
	clients.WriteDB, err = initConnection(cfg, true, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to init write connection: %w", err)
	}

	// Init read connection
	clients.ReadDB, err = initConnection(cfg, false, logger)
	if err != nil {
		clients.WriteDB.Close()
		return nil, fmt.Errorf("failed to init read connection: %w", err)
	}

	logger.Info("Database clients initialized successfully.")
	return clients, nil 
}