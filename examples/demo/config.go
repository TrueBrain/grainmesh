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
	NodePort       string
	ClusterPort    string
	BootstrapPeers []string
}

func readConfig() Config {
	viper.SetEnvPrefix("DEMO")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	viper.SetDefault("config.name", "config")

	viper.SetConfigName(viper.GetString("config.name"))
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	_ = viper.ReadInConfig()

	viper.SetDefault("node.name", "demo")
	viper.SetDefault("node.bind_address", "127.0.0.1")
	viper.SetDefault("node.node_port", "8080")
	viper.SetDefault("node.cluster_port", "8081")

	return Config{
		Name:           viper.GetString("node.name"),
		BindAddress:    viper.GetString("node.bind_address"),
		NodePort:       viper.GetString("node.node_port"),
		ClusterPort:    viper.GetString("node.acluster_portdvertise_port"),
		BootstrapPeers: viper.GetStringSlice("node.bootstrap_peers"),
	}
}

func getLogger() logr.Logger {
	logrusLogger := logrus.StandardLogger()
	logrusLogger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	return logrusr.New(logrusLogger)
}
