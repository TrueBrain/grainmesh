package internal

import (
	"reflect"
	"time"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/extension"
	"github.com/TrueBrain/grainmesh/internal/cluster"
)

type Config struct {
	WebServerPort    string
	WebServerAddress string
	ClusterConfig    *cluster.Config
	GlobalExtensions map[reflect.Type]extension.GlobalExtension
	GracefulTimeout  time.Duration
	IdleTimeout      time.Duration
	SendTimeout      time.Duration
	IsPassiveNode    bool
	Apps             []*app.Config
}

func DefaultConfig() *Config {
	return &Config{
		WebServerPort:    "8082",
		WebServerAddress: "0.0.0.0",
		ClusterConfig:    cluster.DefaultConfig(),
		GlobalExtensions: make(map[reflect.Type]extension.GlobalExtension),
		GracefulTimeout:  30 * time.Second,
		IdleTimeout:      2 * time.Minute,
		SendTimeout:      1 * time.Second,
		IsPassiveNode:    false,
	}
}

type Option func(*Config)
