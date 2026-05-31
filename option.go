package grainmesh

import (
	"net"
	"reflect"
	"time"

	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/extension"
	"github.com/TrueBrain/grainmesh/internal"
)

type Option = internal.Option

// WithPort sets the port for clients to connect to.
// (default: "8080")
//
// This port should be reachable by local clients and all other nodes in the cluster.
func WithPort(port string) Option {
	return func(c *internal.Config) {
		if port == "" {
			return
		}

		c.WebServerPort = port
	}
}

// WithBindAddress sets the bind address to use for the web-server and the in-cluster communication.
// (default: "0.0.0.0")
func WithBindAddress(address string) Option {
	return func(c *internal.Config) {
		if address == "" {
			return
		}

		c.WebServerAddress = address
		c.ClusterConfig.Memberlist.BindAddr = address
	}
}

// WithGracefulTimeout sets the graceful shutdown timeout.
// (default: 30s)
//
// Value should be higher than the graceful timeout of
// WithLeaveTimeout(), or the node might be forcefully
// shutdown premature.
func WithGracefulTimeout(timeout time.Duration) Option {
	return func(c *internal.Config) {
		if timeout < 0 {
			return
		}

		c.GracefulTimeout = timeout
	}
}

// WithIdleTimeout sets the passivation timeout.
// (default: 2m)
//
// Instances that did not receive any message for this amount
// of time will be passivated. This is excluding the time it
// takes to process a message.
func WithIdleTimeout(timeout time.Duration) Option {
	return func(c *internal.Config) {
		if timeout < 0 {
			return
		}

		c.IdleTimeout = timeout
	}
}

// WithPassiveNode configures the node to be passive.
// (default: false)
//
// A passive node is not able to host any application, and can only
// be used to call application instances hosted on active nodes.
func WithPassiveNode() Option {
	return func(c *internal.Config) {
		c.IsPassiveNode = true
		c.WebServerPort = ""
	}
}

// WithPartitionCount sets the partition count of the cluster.
// (default: 271)
//
// The partition count defines how many partitions will be distributed
// between the nodes handling the same application. A few conditions if
// you want to tune this value:
//
//   - Should always be a prime number.
//   - Should never be lower than the highest amount of nodes of the same
//     application type in the same cluster.
//   - Should be fairly high to avoid hot spots, but not too high that
//     rebalancing takes too long.
//
// When a new node is added to the cluster, all partitions are rebalanced,
// and can cause relocation of a partition from one node to the other. This
// has a big impact on performance. Too low values and you get hot spots.
// Too high values and you get a lot of traffic during rebalancing.
//
// If you are unsure about this value, leave the default.
//
// All nodes in a cluster should have the same partition count.
func WithPartitionCount(count int) Option {
	return func(c *internal.Config) {
		if count <= 1 {
			return
		}

		c.ClusterConfig.Consistent.PartitionCount = count
	}
}

// WithPartitionKeySpread sets the partition key spread of the cluster.
// (default: 20)
//
// The higher this number, the less likely it is a single node see hot
// spots. But setting this number too high will cause a lot of traffic
// during rebalancing. A few conditions if you want to tune this value:
//
//   - Cannot be zero. Never.
//   - Cannot be higher than partition-count.
//   - Should be around "partition-count / expected-node-count".
//
// If you are unsure about this value, leave the default.
//
// All nodes in a cluster should have the same partition key spread.
func WithPartitionKeySpread(spread int) Option {
	return func(c *internal.Config) {
		if spread <= 0 {
			return
		}

		c.ClusterConfig.Consistent.ReplicationFactor = spread
	}
}

// WithBootstrapPeers sets the bootstrap peers for the cluster.
// (default: nil)
//
// This should list all peers needed to form a cluster on startup.
// After a cluster is formed, any new node will automatically receive
// all the other nodes in the cluster.
func WithBootstrapPeers(peers []string) Option {
	return func(c *internal.Config) {
		c.ClusterConfig.BootstrapPeers = peers
	}
}

// WithLeaveTimeout sets the graceful timeout for a node to leave the cluster.
// (default: 10s)
//
// If a node takes longer to announce to other nodes it is leaving, it will be
// forcefully shutdown. This can result in temporary unavailability of actor
// instances in the cluster.
func WithLeaveTimeout(timeout time.Duration) Option {
	return func(c *internal.Config) {
		if timeout < 0 {
			return
		}

		c.ClusterConfig.GracefulTimeout = timeout
	}
}

// WithName sets the node name, as announced to other nodes in the cluster.
// (default: "<hostname>:<cluster-port>")
//
// The name should be unique in the cluster. If two nodes announce the same name,
// the cluster assumes the second node to join is a replacement of the first. There
// is no detection for duplicated names.
func WithName(name string) Option {
	return func(c *internal.Config) {
		if name == "" {
			return
		}

		c.ClusterConfig.Memberlist.Name = name
	}
}

// WithClusterPort sets the port to use for in-cluster communication.
// (default: 7946)
//
// This port should be reachable by all other nodes in the cluster.
func WithClusterPort(port string) Option {
	return func(c *internal.Config) {
		if port == "" {
			return
		}

		c.ClusterConfig.Memberlist.BindPort, _ = net.LookupPort("tcp", port)
	}
}

// WithGlobalExtension registers a global extension for the cluster.
// (default: nil)
func WithGlobalExtension(extensions ...extension.GlobalExtension) Option {
	return func(c *internal.Config) {
		for _, ext := range extensions {
			c.GlobalExtensions[reflect.TypeOf(ext)] = ext
		}
	}
}

// WithApp registers one or more applications on this node.
//
// Application packages typically expose a New() helper that returns
// app.Of with options configured locally in that package.
func WithApp(apps ...*app.Config) Option {
	return func(c *internal.Config) {
		c.Apps = append(c.Apps, apps...)
	}
}
