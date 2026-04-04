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

	ServerPort string `mapstructure:"SERVER_PORT"`
	GRPCPort   string `mapstructure:"GRPC_PORT"`

	JwtExpiration time.Duration `mapstructure:"JWT_EXPIRATION"`
	SecretKey     string        `mapstructure:"SECRET_KEY"`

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

	CourseAddr string `mapstructure:"COURSE_ADDR"`
	AuthAddr   string `mapstructure:"AUTH_ADDR"`

	EnrollQueueSize            int           `mapstructure:"ENROLL_QUEUE_SIZE"`
	EnrollWorkerCount          int           `mapstructure:"ENROLL_WORKER_COUNT"`
	EnrollOverflowSlots        int           `mapstructure:"ENROLL_OVERFLOW_SLOTS"`
	EnrollQueueWait            time.Duration `mapstructure:"ENROLL_QUEUE_WAIT"`
	EnrollWorkerTotalTimeout   time.Duration `mapstructure:"ENROLL_WORKER_TOTAL_TIMEOUT"`
	EnrollLockReleaseTimeout   time.Duration `mapstructure:"ENROLL_LOCK_RELEASE_TIMEOUT"`
	EnrollSetCacheWriteTimeout time.Duration `mapstructure:"ENROLL_SET_CACHE_WRITE_TIMEOUT"`

	AuthServiceURL     string        `mapstructure:"AUTH_SERVICE_URL"`
	CourseServiceURL   string        `mapstructure:"COURSE_SERVICE_URL"`
	DecisionServiceURL string        `mapstructure:"DECISION_SERVICE_URL"`
	DefaultDecisionID  int32         `mapstructure:"DEFAULT_DECISION_ID"`
	RuleSyncInterval   time.Duration `mapstructure:"RULE_SYNC_INTERVAL"`
}
