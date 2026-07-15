package message_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/TrueBrain/grainmesh/message"
)

type testGreeter struct {
	Name     string `json:"name"`
	Greeting string `json:"greeting"`
}

var _ = message.Register[testGreeter]("unittest")

func TestRegister_returnsTrue(t *testing.T) {
	t.Parallel()

	type registerOnceType struct{}
	ok := message.Register[registerOnceType]("unittest")
	assert.True(t, ok)
}

func TestToJson_FromJson_roundTrip(t *testing.T) {
	t.Parallel()

	original := &testGreeter{
		Name:     "world",
		Greeting: "hello",
	}

	data, err := message.ToJson(original)
	require.NoError(t, err)
	require.NotEmpty(t, data)

	decoded, err := message.FromJson(data)
	require.NoError(t, err)

	got, ok := decoded.(*testGreeter)
	require.True(t, ok, "expected *testGreeter, got %T", decoded)
	assert.Equal(t, original.Name, got.Name)
	assert.Equal(t, original.Greeting, got.Greeting)
}

func TestToJson_wrapsTypeAndPayload(t *testing.T) {
	t.Parallel()

	original := &testGreeter{Name: "ada", Greeting: "hi"}

	data, err := message.ToJson(original)
	require.NoError(t, err)

	var envelope struct {
		Type    string          `json:"type"`
		Payload json.RawMessage `json:"payload"`
	}
	require.NoError(t, json.Unmarshal(data, &envelope))

	assert.Equal(t, "unittest.testGreeter", envelope.Type)

	var payload testGreeter
	require.NoError(t, json.Unmarshal(envelope.Payload, &payload))
	assert.Equal(t, original.Name, payload.Name)
	assert.Equal(t, original.Greeting, payload.Greeting)
}

func TestToJson_nilMessage(t *testing.T) {
	t.Parallel()

	data, err := message.ToJson(nil)
	require.NoError(t, err)
	assert.Nil(t, data)
}

func TestToJson_unregisteredType(t *testing.T) {
	t.Parallel()

	// Deliberately not registered via Register().
	type orphan struct {
		Value int `json:"value"`
	}

	_, err := message.ToJson(&orphan{Value: 1})
	require.Error(t, err)
}

func TestFromJson_emptyInput(t *testing.T) {
	t.Parallel()

	msg, err := message.FromJson(nil)
	require.NoError(t, err)
	assert.Nil(t, msg)

	msg, err = message.FromJson([]byte{})
	require.NoError(t, err)
	assert.Nil(t, msg)
}

func TestFromJson_invalidJSON(t *testing.T) {
	t.Parallel()

	_, err := message.FromJson([]byte(`{not valid json`))
	require.Error(t, err)
}

func TestFromJson_unknownType(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"type":"unittest.doesNotExist","payload":{}}`)

	_, err := message.FromJson(raw)
	require.Error(t, err)
}

func TestFromJson_invalidPayload(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"type":"unittest.testGreeter","payload":"not an object"}`)

	_, err := message.FromJson(raw)
	require.Error(t, err)
}
