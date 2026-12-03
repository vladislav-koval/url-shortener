package requestid

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		id   string
		want bool
	}{
		{name: "uuid", id: "0b9f3c1e-6c55-4a51-9c1a-2f0c6f1b7a10", want: true},
		{name: "allowed punctuation", id: "req.local_01-a", want: true},
		{name: "max length", id: strings.Repeat("a", 128), want: true},
		{name: "empty", id: "", want: false},
		{name: "too long", id: strings.Repeat("a", 129), want: false},
		{name: "space", id: "req 1", want: false},
		{name: "newline", id: "req\n1", want: false},
		{name: "non-ascii", id: "запрос", want: false},
		{name: "semicolon", id: "req;1", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsValid(tc.id))
		})
	}
}

func TestNew(t *testing.T) {
	first, second := New(), New()

	assert.True(t, IsValid(first))
	assert.NotEqual(t, first, second)
}

func TestContext(t *testing.T) {
	t.Run("round trip", func(t *testing.T) {
		id, ok := FromContext(WithRequestID(context.Background(), "req-1"))

		assert.True(t, ok)
		assert.Equal(t, "req-1", id)
	})

	t.Run("missing", func(t *testing.T) {
		id, ok := FromContext(context.Background())

		assert.False(t, ok)
		assert.Empty(t, id)
	})
}
