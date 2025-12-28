package initialize

import (
	"fmt"

	v "github.com/spf13/viper"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
)

func LoadConfig() (config setting.Config, err error) {
	viper := v.NewWithOptions(v.ExperimentalBindStruct())

	viper.AutomaticEnv()

	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	err = viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(v.ConfigFileNotFoundError); ok {
			return config, fmt.Errorf("config file not found: %w", err)
		} else {
			fmt.Println("config file not found: %w", err)
		}
	}

	err = viper.Unmarshal(&config)
	if err != nil {
		return config, fmt.Errorf("unable to decode config into struct: %w", err)
	}

	// Backward/forward compatible env mapping for DB pool settings.
	// Repo `.env` uses WRITE_MAX_* / READ_MAX_* while struct tags expect DB_WRITE_* / DB_READ_*.
	if config.DBWriteMaxIdleConns == 0 {
		config.DBWriteMaxIdleConns = viper.GetInt("WRITE_MAX_IDLE_CONNS")
	}
	if config.DBWriteMaxOpenConns == 0 {
		config.DBWriteMaxOpenConns = viper.GetInt("WRITE_MAX_OPEN_CONNS")
	}
	if config.DBReadMaxIdleConns == 0 {
		config.DBReadMaxIdleConns = viper.GetInt("READ_MAX_IDLE_CONNS")
	}
	if config.DBReadMaxOpenConns == 0 {
		config.DBReadMaxOpenConns = viper.GetInt("READ_MAX_OPEN_CONNS")
	}

	// Sane defaults (avoid 0 which disables pooling/limits).
	if config.DBWriteMaxIdleConns == 0 {
		config.DBWriteMaxIdleConns = 5
	}
	if config.DBWriteMaxOpenConns == 0 {
		config.DBWriteMaxOpenConns = 20
	}
	if config.DBReadMaxIdleConns == 0 {
		config.DBReadMaxIdleConns = 25
	}
	if config.DBReadMaxOpenConns == 0 {
		config.DBReadMaxOpenConns = 80
	}

	return
}
