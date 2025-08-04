package utils

import (
	"encoding/json"
)

// MapToRawMessage converts a map[string]any to json.RawMessage
// Returns empty RawMessage if input is nil or marshaling fails
func MapToRawMessage(data map[string]any) json.RawMessage {
	if data == nil {
		return nil
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil
	}

	return bytes
}

// RawMessageToMap converts json.RawMessage to map[string]any
// Returns nil if input is empty or unmarshaling fails
func RawMessageToMap(raw json.RawMessage) map[string]any {
	if len(raw) == 0 {
		return nil
	}

	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil
	}

	return data
}

// BytesToMap converts []byte to map[string]any
// Returns nil if input is empty or unmarshaling fails
func BytesToMap(bytes []byte) map[string]any {
	if len(bytes) == 0 {
		return nil
	}

	var data map[string]any
	if err := json.Unmarshal(bytes, &data); err != nil {
		return nil
	}

	return data
}

// MapToBytes converts map[string]any to []byte
// Returns nil if input is nil or marshaling fails
func MapToBytes(data map[string]any) []byte {
	if data == nil {
		return nil
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil
	}

	return bytes
}

// SafeJSONMarshal marshals data to JSON with error handling
// Returns empty byte slice if marshaling fails
func SafeJSONMarshal(data any) []byte {
	if data == nil {
		return nil
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return []byte{}
	}

	return bytes
}

// SafeJSONUnmarshal unmarshals JSON data with error handling
// Returns false if unmarshaling fails
func SafeJSONUnmarshal(data []byte, v any) bool {
	if len(data) == 0 || v == nil {
		return false
	}

	return json.Unmarshal(data, v) == nil
}
