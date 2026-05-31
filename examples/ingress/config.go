package main

import (
	"strings"

	"github.com/bombsimon/logrusr/v4"
	"github.com/go-logr/logr"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Config struct {
	Name           string
	BindAddress    string
	ClusterPort    string
	BootstrapPeers []string
	HttpPort       string
}

func readConfig() Config {
	viper.SetEnvPrefix("IG")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.SetDefault("config.name", "config")

	viper.SetConfigName(viper.GetString("config.name"))
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	_ = viper.ReadInConfig()

	viper.SetDefault("ingress.name", "ingress")
	viper.SetDefault("ingress.bind_address", "127.0.0.1")
	viper.SetDefault("ingress.cluster_port", "9091")
	viper.SetDefault("ingress.http_port", "9092")

	return Config{
		Name:           viper.GetString("ingress.name"),
		BindAddress:    viper.GetString("ingress.bind_address"),
		ClusterPort:    viper.GetString("ingress.cluster_port"),
		BootstrapPeers: viper.GetStringSlice("ingress.bootstrap_peers"),
		HttpPort:       viper.GetString("ingress.http_port"),
	}
}

func getLogger() logr.Logger {
	logrusLogger := logrus.StandardLogger()
	logrusLogger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	return logrusr.New(logrusLogger)
}
