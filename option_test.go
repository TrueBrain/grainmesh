package grainmesh_test

import (
	"net"
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh"
	"github.com/TrueBrain/grainmesh/app"
	"github.com/TrueBrain/grainmesh/extension"
	"github.com/TrueBrain/grainmesh/internal"
	"github.com/TrueBrain/grainmesh/message"
)

type optionTestExtension struct{}

func (optionTestExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return optionTestExtension{}, nil
}

func (optionTestExtension) Stop(extension.Context) error {
	return nil
}

var _ extension.Extension = (*optionTestExtension)(nil)

type otherOptionTestExtension struct{}

func (otherOptionTestExtension) NewInstance(extension.Context) (extension.Extension, error) {
	return otherOptionTestExtension{}, nil
}

func (otherOptionTestExtension) Stop(extension.Context) error {
	return nil
}

var _ extension.Extension = (*otherOptionTestExtension)(nil)

type optionTestApp struct{}

func (a *optionTestApp) OnStart(app.Context) error { return nil }
func (a *optionTestApp) OnMessage(app.Context, message.Message) (message.Message, error) {
	return nil, nil
}
func (a *optionTestApp) OnStop(app.Context) error { return nil }

func TestWithPort(t *testing.T) {
	t.Parallel()

	t.Run("empty is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithPort("")(c)
		assert.Equal(t, "8082", c.WebServerPort)
	})

	t.Run("sets the port", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithPort("9999")(c)
		assert.Equal(t, "9999", c.WebServerPort)
	})
}

func TestWithBindAddress(t *testing.T) {
	t.Parallel()

	t.Run("empty is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithBindAddress("")(c)
		assert.Equal(t, "0.0.0.0", c.WebServerAddress)
	})

	t.Run("sets webserver and memberlist bind address", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithBindAddress("127.0.0.1")(c)
		assert.Equal(t, "127.0.0.1", c.WebServerAddress)
		assert.Equal(t, "127.0.0.1", c.ClusterConfig.Memberlist.BindAddr)
	})
}

func TestWithGracefulTimeout(t *testing.T) {
	t.Parallel()

	t.Run("negative is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithGracefulTimeout(-time.Second)(c)
		assert.Equal(t, 30*time.Second, c.GracefulTimeout)
	})

	t.Run("sets the timeout", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithGracefulTimeout(5 * time.Second)(c)
		assert.Equal(t, 5*time.Second, c.GracefulTimeout)
	})
}

func TestWithIdleTimeout(t *testing.T) {
	t.Parallel()

	t.Run("negative is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithIdleTimeout(-time.Second)(c)
		assert.Equal(t, 2*time.Minute, c.IdleTimeout)
	})

	t.Run("sets the timeout", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithIdleTimeout(90 * time.Second)(c)
		assert.Equal(t, 90*time.Second, c.IdleTimeout)
	})
}

func TestWithPassiveNode(t *testing.T) {
	t.Parallel()

	c := internal.DefaultConfig()
	grainmesh.WithPassiveNode()(c)
	assert.True(t, c.IsPassiveNode)
	assert.Empty(t, c.WebServerPort)
}

func TestWithPartitionCount(t *testing.T) {
	t.Parallel()

	t.Run("one or less is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithPartitionCount(1)(c)
		assert.Equal(t, 271, c.ClusterConfig.Consistent.PartitionCount)
	})

	t.Run("sets the count", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithPartitionCount(509)(c)
		assert.Equal(t, 509, c.ClusterConfig.Consistent.PartitionCount)
	})
}

func TestWithPartitionKeySpread(t *testing.T) {
	t.Parallel()

	t.Run("zero or less is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithPartitionKeySpread(0)(c)
		assert.Equal(t, 20, c.ClusterConfig.Consistent.ReplicationFactor)
	})

	t.Run("sets the spread", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithPartitionKeySpread(5)(c)
		assert.Equal(t, 5, c.ClusterConfig.Consistent.ReplicationFactor)
	})
}

func TestWithBootstrapPeers(t *testing.T) {
	t.Parallel()

	c := internal.DefaultConfig()
	peers := []string{"10.0.0.1:7946", "10.0.0.2:7946"}
	grainmesh.WithBootstrapPeers(peers)(c)
	assert.Equal(t, peers, c.ClusterConfig.BootstrapPeers)
}

func TestWithLeaveTimeout(t *testing.T) {
	t.Parallel()

	t.Run("negative is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithLeaveTimeout(-time.Second)(c)
		assert.Equal(t, 10*time.Second, c.ClusterConfig.GracefulTimeout)
	})

	t.Run("sets the timeout", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithLeaveTimeout(3 * time.Second)(c)
		assert.Equal(t, 3*time.Second, c.ClusterConfig.GracefulTimeout)
	})
}

func TestWithName(t *testing.T) {
	t.Parallel()

	t.Run("empty is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		before := c.ClusterConfig.Memberlist.Name
		grainmesh.WithName("")(c)
		assert.Equal(t, before, c.ClusterConfig.Memberlist.Name)
	})

	t.Run("sets the name", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithName("node-1")(c)
		assert.Equal(t, "node-1", c.ClusterConfig.Memberlist.Name)
	})
}

func TestWithClusterPort(t *testing.T) {
	t.Parallel()

	t.Run("empty is no-op", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		before := c.ClusterConfig.Memberlist.BindPort
		grainmesh.WithClusterPort("")(c)
		assert.Equal(t, before, c.ClusterConfig.Memberlist.BindPort)
	})

	t.Run("sets the port by number", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		grainmesh.WithClusterPort("7777")(c)
		assert.Equal(t, 7777, c.ClusterConfig.Memberlist.BindPort)
	})

	t.Run("resolves a named port", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		want, err := net.LookupPort("tcp", "http")
		require.NoError(t, err)
		grainmesh.WithClusterPort("http")(c)
		assert.Equal(t, want, c.ClusterConfig.Memberlist.BindPort)
	})
}

func TestWithExtension(t *testing.T) {
	t.Parallel()

	t.Run("registers a single extension", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		ext := optionTestExtension{}
		grainmesh.WithExtension(ext)(c)

		got, ok := c.Extensions[reflect.TypeFor[optionTestExtension]()]
		require.True(t, ok)
		assert.Equal(t, ext, got)
	})

	t.Run("registers multiple extensions", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		ext1 := optionTestExtension{}
		ext2 := otherOptionTestExtension{}
		grainmesh.WithExtension(ext1, ext2)(c)

		assert.Len(t, c.Extensions, 2)
		_, ok1 := c.Extensions[reflect.TypeFor[optionTestExtension]()]
		_, ok2 := c.Extensions[reflect.TypeFor[otherOptionTestExtension]()]
		assert.True(t, ok1)
		assert.True(t, ok2)
	})

	t.Run("repeated calls accumulate rather than replace", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		ext1 := optionTestExtension{}
		ext2 := otherOptionTestExtension{}
		grainmesh.WithExtension(ext1)(c)
		grainmesh.WithExtension(ext2)(c)

		assert.Len(t, c.Extensions, 2)
	})
}

func TestWithApp(t *testing.T) {
	t.Parallel()

	t.Run("appends apps across calls", func(t *testing.T) {
		t.Parallel()
		c := internal.DefaultConfig()
		app1 := app.NewConfig[*optionTestApp](app.WithName("app-1"))
		app2 := app.NewConfig[*optionTestApp](app.WithName("app-2"))

		grainmesh.WithApp(app1)(c)
		grainmesh.WithApp(app2)(c)

		require.Len(t, c.Apps, 2)
		assert.Equal(t, "app-1", c.Apps[0].Name)
		assert.Equal(t, "app-2", c.Apps[1].Name)
	})
}
