package cluster

import (
	"strings"

	"github.com/hashicorp/memberlist"
)

type eventDelegate struct {
	service *Service
}

func (e *eventDelegate) NotifyJoin(node *memberlist.Node) {
	meta, err := DecodeMetadata(node.Meta)
	if err != nil {
		e.service.logger.Error(err, "failed to decode metadata for joining node", "node", node.Name)
		return
	}

	memberNode := &Node{
		Node: node,
		meta: meta,
	}

	e.service.logger.Info("node joined", "node", node.Name, "appTypes", strings.Join(meta.AppTypes, ", "))

	e.service.membersMutex.Lock()
	e.service.members[node.Name] = memberNode
	e.service.membersMutex.Unlock()

	e.service.addNodeToAppType(memberNode)
	e.service.triggerRebalance(meta.AppTypes)
	e.service.notifyClusterSize()
}

func (e *eventDelegate) NotifyLeave(node *memberlist.Node) {
	e.service.membersMutex.Lock()

	memberNode, ok := e.service.members[node.Name]
	if !ok {
		e.service.membersMutex.Unlock()
		return
	}

	e.service.logger.Info("node left", "node", node.Name, "appTypes", strings.Join(memberNode.meta.AppTypes, ", "))

	delete(e.service.members, node.Name)
	e.service.membersMutex.Unlock()

	e.service.removeNodeFromAppType(memberNode)
	e.service.triggerRebalance(memberNode.meta.AppTypes)
	e.service.notifyClusterSize()
}

func (e *eventDelegate) NotifyUpdate(node *memberlist.Node) {
}
