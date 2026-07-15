package registries_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/internal/registries"
)

type registryMsgLookup struct{}
type registryMsgPairPing struct{}
type registryMsgPairPong struct{}
type registryMsgReregister struct{}

func TestRegisterMessage_storesNameAndTypeLookups(t *testing.T) {
	t.Parallel()

	msgType := reflect.TypeFor[registryMsgLookup]()
	prefix := uniqueMessagePrefix(t, "ping")

	require.True(t, registries.RegisterMessage(msgType, prefix))

	wantName := prefix + ".registryMsgLookup"

	gotType, ok := registries.LookupMessageByName(wantName)
	require.True(t, ok, "message should be reachable by its registered name")
	assert.Equal(t, msgType, gotType)

	gotName, ok := registries.LookupMessageByType(msgType)
	require.True(t, ok, "message should be reachable by its reflect.Type")
	assert.Equal(t, wantName, gotName)
}

func TestRegisterMessage_secondTypeUsesSamePrefix(t *testing.T) {
	t.Parallel()

	prefix := uniqueMessagePrefix(t, "pair")
	pingType := reflect.TypeFor[registryMsgPairPing]()
	pongType := reflect.TypeFor[registryMsgPairPong]()

	require.True(t, registries.RegisterMessage(pingType, prefix))
	require.True(t, registries.RegisterMessage(pongType, prefix))

	pingName := prefix + ".registryMsgPairPing"
	pongName := prefix + ".registryMsgPairPong"

	gotPingType, _ := registries.LookupMessageByName(pingName)
	gotPongType, _ := registries.LookupMessageByName(pongName)
	gotPingName, _ := registries.LookupMessageByType(pingType)
	gotPongName, _ := registries.LookupMessageByType(pongType)
	assert.Equal(t, pingType, gotPingType)
	assert.Equal(t, pongType, gotPongType)
	assert.Equal(t, pingName, gotPingName)
	assert.Equal(t, pongName, gotPongName)
}

func TestRegisterMessage_reregisterUpdatesTypeLookup(t *testing.T) {
	t.Parallel()

	msgType := reflect.TypeFor[registryMsgReregister]()
	firstPrefix := uniqueMessagePrefix(t, "first")
	secondPrefix := uniqueMessagePrefix(t, "second")

	require.True(t, registries.RegisterMessage(msgType, firstPrefix))
	require.True(t, registries.RegisterMessage(msgType, secondPrefix))

	firstName := firstPrefix + ".registryMsgReregister"
	secondName := secondPrefix + ".registryMsgReregister"

	gotType, ok := registries.LookupMessageByName(secondName)
	require.True(t, ok, "the latest name should resolve to the message type")
	assert.Equal(t, msgType, gotType)
	gotName, _ := registries.LookupMessageByType(msgType)
	assert.Equal(t, secondName, gotName)

	// RegisterMessage only updates the type→name map; the previous name entry remains.
	_, oldNameStillPresent := registries.LookupMessageByName(firstName)
	assert.True(t, oldNameStillPresent, "the previous name mapping is not removed on re-register")
}

func uniqueMessagePrefix(t *testing.T, label string) string {
	t.Helper()
	return "registries_test_" + label + "_" + strings.ReplaceAll(t.Name(), "/", "_")
}
