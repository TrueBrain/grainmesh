package internal

func (s *System) Rebalance(appType string) {
	if _, ok := s.instances[appType]; !ok {
		// If this node is not handling this appType, no need to rebalance.
		return
	}

	s.instancesMutex.Lock()
	defer s.instancesMutex.Unlock()

	active := 0
	drained := 0

	for id, instance := range s.instances[appType] {
		_, isLocal, err := s.cluster.FindNode(appType, id)

		// Stop the instance if it is no longer local.
		// "err" is only set if this is the last node leaving the cluster,
		// as in that case the ring is already cleaned. Meaning there are
		// no more nodes to rebalance to.
		if err != nil || !isLocal {
			instance.Stop()
			drained++
		} else {
			active++
		}
	}

	s.logger.Info("rebalance complete", "active", active, "drained", drained, "appType", appType)
}
