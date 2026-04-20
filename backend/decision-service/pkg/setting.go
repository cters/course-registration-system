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
	WriteDBUser     string `mapstructure:"WRITE_DB_USER"`
	WriteDBPass     string `mapstructure:"WRITE_DB_PASSWORD"`
	WriteDBHost     string `mapstructure:"WRITE_DB_HOST"`
	WriteDBPort     string `mapstructure:"WRITE_DB_PORT"`
	WriteDBName     string `mapstructure:"WRITE_DB_NAME"`
	WriteDBSSL      string `mapstructure:"WRITE_DB_SSL"`

	ReadDBUser     string `mapstructure:"READ_DB_USER"`
	ReadDBPass     string `mapstructure:"READ_DB_PASSWORD"`
	ReadDBHost     string `mapstructure:"READ_DB_HOST"`
	ReadDBPort     string `mapstructure:"READ_DB_PORT"`
	ReadDBName     string `mapstructure:"READ_DB_NAME"`
	ReadDBSSL      string `mapstructure:"READ_DB_SSL"`

	DBWriteMaxIdleConns int `mapstructure:"WRITE_MAX_IDLE_CONNS"`
	DBWriteMaxOpenConns int `mapstructure:"WRITE_MAX_OPEN_CONNS"`
	DBReadMaxIdleConns  int `mapstructure:"READ_MAX_IDLE_CONNS"`
	DBReadMaxOpenConns  int `mapstructure:"READ_MAX_OPEN_CONNS"`

	ServerPort string `mapstructure:"SERVER_PORT"`
	GrpcPort   string `mapstructure:"GRPC_PORT"`

	JwtExpiration time.Duration `mapstructure:"JWT_EXPIRATION"`
	SecretKey     string    `mapstructure:"SECRET_KEY"`

	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     int    `mapstructure:"REDIS_PORT"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`
	RedisExpire   int    `mapstructure:"REDIS_EXPIRE_MINUTES"`

	LogLevel     string `mapstructure:"LOG_LEVEL"`
	LogFile      string `mapstructure:"LOG_FILE"`
	LogMaxSize   int    `mapstructure:"LOG_MAX_SIZE"`
	LogMaxBackup int    `mapstructure:"LOG_MAX_BACKUP"`
	LogMaxAge    int    `mapstructure:"LOG_MAX_AGE"`
	LogCompress  bool   `mapstructure:"LOG_COMPRESS"`

	GeminiAPIKey    string `mapstructure:"GEMINI_API_KEY"`
	GeminiModelName string `mapstructure:"GEMINI_MODEL_NAME"`

	// AI provider selection — defaults to "gemini" for backward compatibility.
	AIProvider  string `mapstructure:"AI_PROVIDER"`
	AIModel     string `mapstructure:"AI_MODEL"`
	AITimeoutMs int    `mapstructure:"AI_TIMEOUT_MS"`

	// Canary routing: CanaryWeight (0.0–1.0) of traffic goes to CanaryAIProvider.
	CanaryAIProvider string  `mapstructure:"CANARY_AI_PROVIDER"`
	CanaryAIModel    string  `mapstructure:"CANARY_AI_MODEL"`
	CanaryWeight     float64 `mapstructure:"CANARY_WEIGHT"`

	// DevMode disables JWT auth on agent routes when true.
	// Never set in production — use environment-specific config files.
	DevMode bool `mapstructure:"DEV_MODE"`
}