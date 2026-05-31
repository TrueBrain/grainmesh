package cluster

import (
	"github.com/cespare/xxhash/v2"
)

type hasher struct{}

func (h hasher) Sum64(data []byte) uint64 {
	return xxhash.Sum64(data)
}

type member struct {
	Name    string // Name of the node as announced via gossip.
	Address string // Address of the node as announced via gossip.
	Port    string // Port of the node as indicated by the remote node.
}

func (m member) String() string {
	return m.Name
}
