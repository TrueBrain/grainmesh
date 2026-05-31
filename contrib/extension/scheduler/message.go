package scheduler

import (
	"encoding/json"
	"time"

	"github.com/TrueBrain/grainmesh/message"
)

type Schedule struct {
	AppType    string          `json:"app_name"`
	InstanceID string          `json:"id"`
	Data       json.RawMessage `json:"data"`
	TriggerAt  time.Time       `json:"trigger_at"`
}

type Clear struct {
	AppType    string `json:"app_name"`
	InstanceID string `json:"id"`
}

type Startup struct{}

var _ = message.Register[Schedule]("internal.scheduler")
var _ = message.Register[Clear]("internal.scheduler")
var _ = message.Register[Startup]("internal.scheduler")
