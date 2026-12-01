package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJSONText_Scan(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  JSONText
	}{
		{"string from postgres text column", `{"reason":"expired"}`, JSONText(`{"reason":"expired"}`)},
		{"bytes", []byte(`{"a":1}`), JSONText(`{"a":1}`)},
		{"null", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got JSONText
			require.NoError(t, got.Scan(tt.value))
			assert.Equal(t, tt.want, got)
		})
	}

	t.Run("bytes are copied, not aliased", func(t *testing.T) {
		src := []byte(`{"a":1}`)
		var got JSONText
		require.NoError(t, got.Scan(src))
		src[2] = 'b'
		assert.Equal(t, JSONText(`{"a":1}`), got)
	})

	t.Run("unsupported type errors", func(t *testing.T) {
		var got JSONText
		assert.Error(t, got.Scan(42))
	})
}

func TestJSONText_Value(t *testing.T) {
	v, err := JSONText(`{"a":1}`).Value()
	require.NoError(t, err)
	assert.Equal(t, `{"a":1}`, v)

	v, err = JSONText(nil).Value()
	require.NoError(t, err)
	assert.Nil(t, v)
}

func TestJSONText_MarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		in   JSONText
		want string
	}{
		{"object is emitted raw", JSONText(`{"a":1}`), `{"a":1}`},
		{"empty is null", nil, `null`},
		{"legacy non-JSON text is quoted", JSONText(`not json`), `"not json"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.in)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}

func TestAuditLog_MetadataRoundTrip(t *testing.T) {
	log := NewAuditLog(nil, AuditActionAccessRequestCreate, ResourceTypeAccessRequest, nil).
		WithMetadata(map[string]any{"role": "admin"})

	data, err := json.Marshal(log)
	require.NoError(t, err)

	var decoded struct {
		Metadata map[string]any `json:"metadata"`
	}
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, "admin", decoded.Metadata["role"])

	var back AuditLog
	require.NoError(t, json.Unmarshal(data, &back))
	assert.JSONEq(t, `{"role":"admin"}`, string(back.Metadata))
}
