package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/TrueBrain/grainmesh"
	schedulerapp "github.com/TrueBrain/grainmesh/contrib/app/scheduler"
	"github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
	"github.com/TrueBrain/grainmesh/contrib/extension/storage"
)

func main() {
	ctx, shutdownFunc := context.WithCancel(context.Background())
	defer shutdownFunc()

	config := readConfig()

	node, err := grainmesh.New(
		getLogger(),
		grainmesh.WithName(config.Name),
		grainmesh.WithBindAddress(config.BindAddress),
		grainmesh.WithClusterPort(config.ClusterPort),
		grainmesh.WithBootstrapPeers(config.BootstrapPeers),
		grainmesh.WithPort(config.NodePort),
		grainmesh.WithApp(schedulerapp.New()),
		grainmesh.WithExtension(storage.New()),
	)
	if err != nil {
		panic(err)
	}

	if err := node.Start(ctx); err != nil {
		panic(err)
	}
	defer node.Shutdown(ctx)

	// Schedule a message to the default scheduler. If the scheduler isn't running in
	// the cluster yet, this will make sure it is started. And otherwise this is a no-op.
	if err := node.Tell(ctx, "Scheduler", "default", &scheduler.Startup{}); err != nil {
		panic(err)
	}

	// Wait for CTRL+C or SIGTERM.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
}
