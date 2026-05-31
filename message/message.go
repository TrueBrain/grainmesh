package message

import (
	"reflect"

	"github.com/TrueBrain/grainmesh/internal/message"
	"github.com/TrueBrain/grainmesh/internal/registries"
)

// Message represents a message that can be sent to applications.
type Message = message.Message

// Register registers a Go struct as a message type.
//
// These structs should be JSON encodable, as this is used
// for (de)serialization of message. Ensure to set "json"
// tags on fields.
//
// Prefix can be used to group messages, for example "myapp"
// or "myapp.subsystem".
// The prefix "internal" is reserved for internal messaging.
//
// The prefix + struct name is used as the name, and should
// be unique throughout the cluster to avoid issues.
func Register[T Message](prefix string) bool {
	var zero T
	t := reflect.TypeOf(zero)

	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	registries.RegisterMessage(t, prefix)

	return true
}

// FromJson converts a message from JSON.
//
// Expects a JSON message encoded with ToJson().
func FromJson(data []byte) (Message, error) {
	return message.FromJson(data)
}

// ToJson converts a message to JSON.
//
// This JSON message contains both the type and the payload.
// It can safely be sent over the network and decoded back
// into a Message via FromJson().
func ToJson(m Message) ([]byte, error) {
	return message.ToJson(m)
}
