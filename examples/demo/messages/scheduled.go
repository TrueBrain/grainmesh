package messages

import "github.com/TrueBrain/grainmesh/message"

type ScheduledMessage struct {
	Text string `json:"text"`
}

var _ = message.Register[ScheduledMessage]("demoapp")
