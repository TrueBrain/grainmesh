package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/TrueBrain/grainmesh"
	"github.com/TrueBrain/grainmesh/contrib/extension/scheduler"
	demoapp "github.com/TrueBrain/grainmesh/examples/demo/app"
)

func main() {
	ctx, shutdownFunc := context.WithCancel(context.Background())
	defer shutdownFunc()

	config := readConfig()

	node, err := grainmesh.New(
		getLogger(),
		grainmesh.WithName(config.Name),
		grainmesh.WithBindAddress(config.BindAddress),
		grainmesh.WithPort(config.NodePort),
		grainmesh.WithClusterPort(config.ClusterPort),
		grainmesh.WithBootstrapPeers(config.BootstrapPeers),
		grainmesh.WithApp(demoapp.New()),
		grainmesh.WithExtension(scheduler.New()),
	)
	if err != nil {
		panic(err)
	}

	if err := node.Start(ctx); err != nil {
		panic(err)
	}
	defer node.Shutdown(ctx)

	// Wait for CTRL+C or SIGTERM.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
}
