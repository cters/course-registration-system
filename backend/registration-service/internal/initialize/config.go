package initialize

import (
	"fmt"

	v "github.com/spf13/viper"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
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

	return
}
