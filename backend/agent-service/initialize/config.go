package initialize

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort string `mapstructure:"SERVER_PORT"`

	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     int    `mapstructure:"REDIS_PORT"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	// ConversationTTL is how long conversations are retained in Redis.
	ConversationTTL time.Duration `mapstructure:"CONVERSATION_TTL"`

	// MaxHistoryMessages caps how many past messages are loaded into the AI prompt.
	MaxHistoryMessages int `mapstructure:"MAX_HISTORY_MESSAGES"`

	// MaxMessagesPerConversation caps the Redis list size per conversation.
	MaxMessagesPerConversation int `mapstructure:"MAX_MESSAGES_PER_CONVERSATION"`

	// MaxMessageLength is the max rune count accepted from the user before truncation.
	MaxMessageLength int `mapstructure:"MAX_MESSAGE_LENGTH"`

	DecisionServiceURL string `mapstructure:"DECISION_SERVICE_URL"`

	GeminiAPIKey    string `mapstructure:"GEMINI_API_KEY"`
	GeminiModelName string `mapstructure:"GEMINI_MODEL_NAME"`

	LogLevel string `mapstructure:"LOG_LEVEL"`

	// DevMode disables JWT auth when true (demo only).
	DevMode bool `mapstructure:"DEV_MODE"`
}

func LoadConfig() (Config, error) {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	// Defaults
	viper.SetDefault("SERVER_PORT", "9095")
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", 26379)
	viper.SetDefault("REDIS_PASSWORD", "")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("CONVERSATION_TTL", "24h")
	viper.SetDefault("MAX_HISTORY_MESSAGES", 10)
	viper.SetDefault("MAX_MESSAGES_PER_CONVERSATION", 200)
	viper.SetDefault("MAX_MESSAGE_LENGTH", 2000)
	viper.SetDefault("DECISION_SERVICE_URL", "http://localhost:9094")
	viper.SetDefault("GEMINI_API_KEY", "")
	viper.SetDefault("GEMINI_MODEL_NAME", "gemini-2.0-flash")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("DEV_MODE", false)

	_ = viper.ReadInConfig() // optional — env vars take precedence

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return cfg, fmt.Errorf("unmarshal config: %w", err)
	}

	if cfg.ConversationTTL == 0 {
		cfg.ConversationTTL = 24 * time.Hour
	}

	return cfg, nil
}
