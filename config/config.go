package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port    string
		Timeout time.Duration
		CORS    []string
	}
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
		Name     string
	}
	JWT struct {
		AccessSecret  string
		RefreshSecret string
		AccessExpiry  time.Duration
		RefreshExpiry time.Duration
	}
}

var AppConfig Config

func InitConfig() {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file, %s", err)
	}

	AppConfig.Server.Port = viper.GetString("APP_PORT")
	AppConfig.Database.Host = viper.GetString("DB_HOST")
	AppConfig.Database.Port = viper.GetInt("DB_PORT")
	AppConfig.Database.User = viper.GetString("DB_USER")
	AppConfig.Database.Password = viper.GetString("DB_PASSWORD")
	AppConfig.Database.Name = viper.GetString("DB_NAME")
	AppConfig.JWT.AccessSecret = viper.GetString("JWT_ACCESS_SECRET")
	AppConfig.JWT.RefreshSecret = viper.GetString("JWT_REFRESH_SECRET")
	AppConfig.JWT.AccessExpiry = viper.GetDuration("JWT_ACCESS_EXPIRY")
	AppConfig.JWT.RefreshExpiry = viper.GetDuration("JWT_REFRESH_EXPIRY")

}
