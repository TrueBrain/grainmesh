package cluster

import (
	"errors"
	"fmt"
	"net"

	"github.com/buraksezer/consistent"
)

var (
	ErrUnknownAppType = errors.New("unknown application type")
	ErrNotFound       = errors.New("not found")
)

func (s *Service) addNodeToAppType(node *Node) {
	s.nodeAppTypesMutex.Lock()
	defer s.nodeAppTypesMutex.Unlock()

	for _, appType := range node.meta.AppTypes {
		ring, ok := s.nodeAppTypes[appType]
		if !ok {
			ring = consistent.New(nil, *s.config.Consistent)
			s.nodeAppTypes[appType] = ring
		}

		ring.Add(&member{
			Name:    node.Name,
			Address: node.Addr.String(),
			Port:    node.meta.NodePort,
		})
	}
}

func (s *Service) removeNodeFromAppType(node *Node) {
	s.nodeAppTypesMutex.Lock()
	defer s.nodeAppTypesMutex.Unlock()

	for _, ring := range s.nodeAppTypes {
		ring.Remove(node.Name)
	}
}

func (s *Service) triggerRebalance(appTypes []string) {
	if s.rebalanceFn == nil {
		return
	}

	s.nodeAppTypesMutex.RLock()
	defer s.nodeAppTypesMutex.RUnlock()

	for _, appType := range appTypes {
		go s.rebalanceFn(appType)
	}
}

// FindNode returns the address of the node that owns the given key.
func (s *Service) FindNode(appType string, id string) (string, bool, error) {
	s.nodeAppTypesMutex.RLock()
	defer s.nodeAppTypesMutex.RUnlock()

	cNodes, ok := s.nodeAppTypes[appType]
	if !ok {
		return "", false, fmt.Errorf("%w: %s", ErrUnknownAppType, appType)
	}

	cMember := cNodes.LocateKey([]byte(id))
	if cMember == nil {
		// In theory this should never be possible; protect against it anyway.
		return "", false, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	member := cMember.(*member)

	isLocal := member.Name == s.localName
	return net.JoinHostPort(member.Address, member.Port), isLocal, nil
}
