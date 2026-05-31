package messages

import "github.com/TrueBrain/grainmesh/message"

type HelloRequest struct {
	Text string `json:"text"`
}

type HelloResponse struct {
	Text string `json:"text"`
}

// grainmesh uses an auto-registration mechanism for messages.
// Using the message (via Go's typing) will automatically include this package.
// As a result, the message will automatically be registered and become
// available for that application and on that node.
var _ = message.Register[HelloRequest]("demoapp")
var _ = message.Register[HelloResponse]("demoapp")
