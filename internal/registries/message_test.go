package registries_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/registries"
)

// registryMsgPing is only used to exercise RegisterMessage in these tests.
type registryMsgPing struct{}

// registryMsgPong is only used to exercise RegisterMessage with another type.
type registryMsgPong struct{}

func TestRegisterMessage_storesNameAndTypeLookups(t *testing.T) {
	t.Parallel()

	msgType := reflect.TypeOf(registryMsgPing{})
	prefix := uniqueMessagePrefix(t, "ping")

	require.True(t, registries.RegisterMessage(msgType, prefix))

	wantName := prefix + ".registryMsgPing"

	gotType, ok := registries.RegistryMessageByName[wantName]
	require.True(t, ok, "message should be reachable by its registered name")
	assert.Equal(t, msgType, gotType)

	gotName, ok := registries.RegistryMessageByType[msgType]
	require.True(t, ok, "message should be reachable by its reflect.Type")
	assert.Equal(t, wantName, gotName)
}

func TestRegisterMessage_secondTypeUsesSamePrefix(t *testing.T) {
	t.Parallel()

	prefix := uniqueMessagePrefix(t, "pair")
	pingType := reflect.TypeOf(registryMsgPing{})
	pongType := reflect.TypeOf(registryMsgPong{})

	require.True(t, registries.RegisterMessage(pingType, prefix))
	require.True(t, registries.RegisterMessage(pongType, prefix))

	pingName := prefix + ".registryMsgPing"
	pongName := prefix + ".registryMsgPong"

	assert.Equal(t, pingType, registries.RegistryMessageByName[pingName])
	assert.Equal(t, pongType, registries.RegistryMessageByName[pongName])
	assert.Equal(t, pingName, registries.RegistryMessageByType[pingType])
	assert.Equal(t, pongName, registries.RegistryMessageByType[pongType])
}

func TestRegisterMessage_reregisterUpdatesTypeLookup(t *testing.T) {
	t.Parallel()

	msgType := reflect.TypeOf(registryMsgPing{})
	firstPrefix := uniqueMessagePrefix(t, "first")
	secondPrefix := uniqueMessagePrefix(t, "second")

	require.True(t, registries.RegisterMessage(msgType, firstPrefix))
	require.True(t, registries.RegisterMessage(msgType, secondPrefix))

	firstName := firstPrefix + ".registryMsgPing"
	secondName := secondPrefix + ".registryMsgPing"

	gotType, ok := registries.RegistryMessageByName[secondName]
	require.True(t, ok, "the latest name should resolve to the message type")
	assert.Equal(t, msgType, gotType)
	assert.Equal(t, secondName, registries.RegistryMessageByType[msgType])

	// RegisterMessage only updates the type→name map; the previous name entry remains.
	_, oldNameStillPresent := registries.RegistryMessageByName[firstName]
	assert.True(t, oldNameStillPresent, "the previous name mapping is not removed on re-register")
}

func uniqueMessagePrefix(t *testing.T, label string) string {
	t.Helper()
	return "registries_test_" + label + "_" + strings.ReplaceAll(t.Name(), "/", "_")
}
