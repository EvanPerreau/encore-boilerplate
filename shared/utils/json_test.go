package utils

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMapToRawMessage(t *testing.T) {
	t.Run("valid map", func(t *testing.T) {
		input := map[string]any{"key": "value"}
		raw := MapToRawMessage(input)

		require.NotNil(t, raw)
		var decoded map[string]any
		err := json.Unmarshal(raw, &decoded)
		require.NoError(t, err)
		assert.Equal(t, input, decoded)
	})

	t.Run("nil input", func(t *testing.T) {
		raw := MapToRawMessage(nil)
		assert.Nil(t, raw)
	})
}

func TestRawMessageToMap(t *testing.T) {
	t.Run("valid raw message", func(t *testing.T) {
		raw := json.RawMessage(`{"key":"value"}`)
		result := RawMessageToMap(raw)
		require.NotNil(t, result)
		assert.Equal(t, "value", result["key"])
	})

	t.Run("empty input", func(t *testing.T) {
		result := RawMessageToMap(json.RawMessage{})
		assert.Nil(t, result)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		raw := json.RawMessage(`{invalid}`)
		result := RawMessageToMap(raw)
		assert.Nil(t, result)
	})
}

func TestBytesToMap(t *testing.T) {
	t.Run("valid bytes", func(t *testing.T) {
		input := []byte(`{"key":"value"}`)
		result := BytesToMap(input)
		require.NotNil(t, result)
		assert.Equal(t, "value", result["key"])
	})

	t.Run("empty input", func(t *testing.T) {
		result := BytesToMap([]byte{})
		assert.Nil(t, result)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		result := BytesToMap([]byte(`not-json`))
		assert.Nil(t, result)
	})
}

func TestMapToBytes(t *testing.T) {
	t.Run("valid map", func(t *testing.T) {
		input := map[string]any{"key": "value"}
		result := MapToBytes(input)
		require.NotNil(t, result)

		var decoded map[string]any
		err := json.Unmarshal(result, &decoded)
		require.NoError(t, err)
		assert.Equal(t, input, decoded)
	})

	t.Run("nil input", func(t *testing.T) {
		result := MapToBytes(nil)
		assert.Nil(t, result)
	})
}

func TestSafeJSONMarshal(t *testing.T) {
	t.Run("valid data", func(t *testing.T) {
		data := map[string]any{"foo": "bar"}
		result := SafeJSONMarshal(data)
		require.NotEmpty(t, result)

		var decoded map[string]any
		err := json.Unmarshal(result, &decoded)
		require.NoError(t, err)
		assert.Equal(t, data, decoded)
	})

	t.Run("nil input", func(t *testing.T) {
		result := SafeJSONMarshal(nil)
		assert.Nil(t, result)
	})
}

func TestSafeJSONUnmarshal(t *testing.T) {
	t.Run("valid input", func(t *testing.T) {
		jsonBytes := []byte(`{"foo":"bar"}`)
		var target map[string]any
		ok := SafeJSONUnmarshal(jsonBytes, &target)
		assert.True(t, ok)
		assert.Equal(t, "bar", target["foo"])
	})

	t.Run("invalid input", func(t *testing.T) {
		jsonBytes := []byte(`not_json`)
		var target map[string]any
		ok := SafeJSONUnmarshal(jsonBytes, &target)
		assert.False(t, ok)
	})

	t.Run("empty input", func(t *testing.T) {
		var target map[string]any
		ok := SafeJSONUnmarshal([]byte{}, &target)
		assert.False(t, ok)
	})

	t.Run("nil target", func(t *testing.T) {
		ok := SafeJSONUnmarshal([]byte(`{"foo":"bar"}`), nil)
		assert.False(t, ok)
	})
}

func TestSafeJSONMarshal_InvalidData(t *testing.T) {
	data := map[string]any{
		"bad": make(chan int), // json.Marshal fails on channels
	}
	result := SafeJSONMarshal(data)
	assert.Empty(t, result)
}

func TestMapToBytes_InvalidData(t *testing.T) {
	data := map[string]any{
		"fail": func() {}, // function is not serializable
	}
	result := MapToBytes(data)
	assert.Nil(t, result)
}

func TestMapToRawMessage_InvalidData(t *testing.T) {
	data := map[string]any{
		"fail": func() {}, // function is not serializable
	}
	result := MapToRawMessage(data)
	assert.Nil(t, result)
}
