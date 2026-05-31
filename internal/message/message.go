package message

import (
	"reflect"

	"github.com/TrueBrain/grainmesh/internal/registries"
)

// Message represents a message that can be sent to applications.
type Message any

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
// The struct name is used as the name, and should be unique
// throughout the cluster to avoid confusion.
func Register[T Message](prefix string) bool {
	var zero T
	t := reflect.TypeOf(zero)

	registries.RegisterMessage(t, prefix)

	return true
}

// IsRegistered checks if a message type is registered.
func IsRegistered(msg Message) error {
	_, err := GetTypeByName(msg)
	return err
}
