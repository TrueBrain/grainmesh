package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/TrueBrain/grainmesh"
	"github.com/TrueBrain/grainmesh/examples/ingress/webserver"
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
		grainmesh.WithPassiveNode(), // Ingress is a passive node: it doesn't run any apps.
	)
	if err != nil {
		panic(err)
	}
	websrv := webserver.New(getLogger(), &node, config.BindAddress, config.HttpPort)

	if err := node.Start(ctx); err != nil {
		panic(err)
	}
	defer node.Shutdown(ctx)

	if err := websrv.Start(ctx); err != nil {
		panic(err)
	}
	defer websrv.Shutdown(ctx)

	// Wait for CTRL+C or SIGTERM.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
}
