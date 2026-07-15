package message

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/TrueBrain/grainmesh/internal/registries"
)

// ErrUnknownType is returned when an unknown message type is encountered.
//
// In most cases, this means the message is not registered via Register().
var ErrUnknownType = errors.New("unknown message type")

type wrapper struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

// FromJson converts a message from JSON.
func FromJson(data []byte) (Message, error) {
	if len(data) == 0 {
		return nil, nil
	}

	var wrapper wrapper
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}

	message, err := createInstance(wrapper.Type)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(wrapper.Payload, message); err != nil {
		return nil, err
	}

	return message, nil
}

// ToJson converts a message to JSON.
func ToJson(message Message) ([]byte, error) {
	if message == nil {
		return nil, nil
	}

	type_, err := GetTypeByName(message)
	if err != nil {
		return nil, err
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(wrapper{
		Type:    type_,
		Payload: payload,
	})
	if err != nil {
		return nil, err
	}

	return data, nil
}

func createInstance(name string) (Message, error) {
	t, ok := registries.LookupMessageByName(name)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnknownType, name)
	}

	return reflect.New(t).Interface(), nil
}

// GetTypeByName returns the type name of a message.
func GetTypeByName(msg Message) (string, error) {
	if msg == nil {
		return "", ErrUnknownType
	}

	t := reflect.TypeOf(msg)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	name, ok := registries.LookupMessageByType(t)
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrUnknownType, t.Name())
	}

	return name, nil
}
