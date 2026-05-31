package cluster

import (
	"time"

	"github.com/buraksezer/consistent"
	"github.com/hashicorp/memberlist"
)

type Config struct {
	Consistent *consistent.Config
	Memberlist *memberlist.Config
	Delegate   *Metadata

	BootstrapPeers  []string
	GracefulTimeout time.Duration
	RebalanceFn     func(appType string)
}

func DefaultConfig() *Config {
	return &Config{
		Consistent: &consistent.Config{
			PartitionCount:    271,
			ReplicationFactor: 20,
			Hasher:            hasher{},
		},
		Memberlist: memberlist.DefaultLANConfig(),
		Delegate:   &Metadata{},

		GracefulTimeout: 10 * time.Second,
	}
}

func NewConfig(opts ...Option) *Config {
	config := DefaultConfig()

	for _, opt := range opts {
		opt(config)
	}

	return config
}

type Option func(*Config)

// WithNodePort sets the port to announce to the rest of the cluster
// to use for HTTP communication.
func WithNodePort(port string) Option {
	return func(c *Config) {
		c.Delegate.NodePort = port
	}
}

// WithApps sets the application types this node supports.
func WithApps(appType ...string) Option {
	return func(c *Config) {
		c.Delegate.AppTypes = append(c.Delegate.AppTypes, appType...)
	}
}

// WithRebalanceFn sets the rebalance callback.
func WithRebalanceFn(fn func(appType string)) Option {
	return func(c *Config) {
		c.RebalanceFn = fn
	}
}
