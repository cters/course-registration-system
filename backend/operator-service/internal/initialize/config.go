package initialize

import (
	"fmt"

	"github.com/spf13/viper"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/pkg"
)

func LoadConfig() (config setting.Config, err error) {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	err = viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return config, fmt.Errorf("config file not found: %w", err)
		}
		return config, fmt.Errorf("error reading config file: %w", err)
	}

	viper.SetConfigFile(".env.secret")
	err = viper.MergeInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return config, fmt.Errorf("error reading config file: %w", err)
		} else {
			fmt.Println("config file not found: %w", err)
		}
	}

	viper.AutomaticEnv()

	err = viper.Unmarshal(&config)
	if err != nil {
		return config, fmt.Errorf("unable to decode config into struct: %w", err)
	}

	fmt.Println(config)

	return
}
