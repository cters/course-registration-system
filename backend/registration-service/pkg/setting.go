package setting

import (
	"database/sql"
	"time"
)

type DatabaseClients struct {
	WriteDB *sql.DB
	ReadDB  *sql.DB
}

type Config struct {
	DBUser     string `mapstructure:"DB_USER"`
	DBPass     string `mapstructure:"DB_PASSWORD"`
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBName     string `mapstructure:"DB_NAME"`
	DBSSL      string `mapstructure:"DB_SSL"`
	DBReadHost string `mapstructure:"DB_READ_HOST"`
	ServerPort string `mapstructure:"SERVER_PORT"`
	GRPCPort   string `mapstructure:"GRPC_PORT"`

	JwtExpiration time.Duration `mapstructure:"JWT_EXPIRATION"`
	SecretKey     string    `mapstructure:"SECRET_KEY"`

	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     int    `mapstructure:"REDIS_PORT"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`
	RedisExpire   int    `mapstructure:"REDIS_EXPIRE_MINUTES"`

	DBWriteMaxIdleConns int    `mapstructure:"DB_WRITE_MAX_IDLE_CONNS"`
	DBWriteMaxOpenConns int    `mapstructure:"DB_WRITE_MAX_OPEN_CONNS"`
	DBReadMaxIdleConns  int    `mapstructure:"DB_READ_MAX_IDLE_CONNS"`
	DBReadMaxOpenConns  int    `mapstructure:"DB_READ_MAX_OPEN_CONNS"`

	LogLevel     string `mapstructure:"LOG_LEVEL"`
	LogFile      string `mapstructure:"LOG_FILE"`
	LogMaxSize   int    `mapstructure:"LOG_MAX_SIZE"`
	LogMaxBackup int    `mapstructure:"LOG_MAX_BACKUP"`
	LogMaxAge    int    `mapstructure:"LOG_MAX_AGE"`
	LogCompress  bool   `mapstructure:"LOG_COMPRESS"`

	CourseAddr string `mapstructure:"COURSE_ADDR"`

	FlowableBaseURL  string `mapstructure:"FLOWABLE_BASE_URL"`
	FlowableUsername string `mapstructure:"FLOWABLE_USERNAME"`
	FlowablePassword string `mapstructure:"FLOWABLE_PASSWORD"`
	FlowableDecisionKey string `mapstructure:"FLOWABLE_DECISION_KEY"`

	CourseServiceURL string `mapstructure:"COURSE_SERVICE_URL"`
}