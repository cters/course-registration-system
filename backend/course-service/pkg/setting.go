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
	WriteDBUser         string `mapstructure:"WRITE_DB_USER"`
	WriteDBPass         string `mapstructure:"WRITE_DB_PASSWORD"`
	WriteDBHost         string `mapstructure:"WRITE_DB_HOST"`
	WriteDBPort         string `mapstructure:"WRITE_DB_PORT"`
	WriteDBName         string `mapstructure:"WRITE_DB_NAME"`
	WriteDBSSL          string `mapstructure:"WRITE_DB_SSL"`
	DBWriteMaxIdleConns int    `mapstructure:"DB_WRITE_MAX_IDLE_CONNS"`
	DBWriteMaxOpenConns int    `mapstructure:"DB_WRITE_MAX_OPEN_CONNS"`

	ReadDBUser         string `mapstructure:"READ_DB_USER"`
	ReadDBPass         string `mapstructure:"READ_DB_PASSWORD"`
	ReadDBHost         string `mapstructure:"READ_DB_HOST"`
	ReadDBPort         string `mapstructure:"READ_DB_PORT"`
	ReadDBName         string `mapstructure:"READ_DB_NAME"`
	ReadDBSSL          string `mapstructure:"READ_DB_SSL"`
	DBReadMaxIdleConns int    `mapstructure:"DB_READ_MAX_IDLE_CONNS"`
	DBReadMaxOpenConns int    `mapstructure:"DB_READ_MAX_OPEN_CONNS"`
	DBQueryTimeout     int    `mapstructure:"DB_QUERY_TIMEOUT"`

	ServerPort string `mapstructure:"SERVER_PORT"`
	GRPCPort   string `mapstructure:"GRPC_PORT"`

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

	JwtExpiration time.Duration `mapstructure:"JWT_EXPIRATION"`
	SecretKey     string        `mapstructure:"SECRET_KEY"`

	AuthServiceURL         string `mapstructure:"AUTH_SERVICE_URL"`
	RegistrationServiceURL string `mapstructure:"REGISTRATION_SERVICE_URL"`
}
