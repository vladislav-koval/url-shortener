package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/vladislav-koval/url-shortener/internal/platform/logger"
	"github.com/vladislav-koval/url-shortener/internal/platform/requestid"
)

func TestRequestID(t *testing.T) {
	tests := []struct {
		name   string
		header string
		check  func(t *testing.T, id string)
	}{
		{
			name:   "valid header is kept",
			header: "req-local-1",
			check: func(t *testing.T, id string) {
				assert.Equal(t, "req-local-1", id)
			},
		},
		{
			name: "missing header is generated",
			check: func(t *testing.T, id string) {
				assert.True(t, requestid.IsValid(id))
			},
		},
		{
			name:   "too long header is replaced",
			header: strings.Repeat("a", 129),
			check: func(t *testing.T, id string) {
				assert.True(t, requestid.IsValid(id))
				assert.NotEqual(t, strings.Repeat("a", 129), id)
			},
		},
		{
			name:   "invalid chars header is replaced",
			header: "req 1;drop",
			check: func(t *testing.T, id string) {
				assert.True(t, requestid.IsValid(id))
				assert.NotEqual(t, "req 1;drop", id)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var (
				contextID string
				found     bool
			)

			next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				contextID, found = requestid.FromContext(r.Context())
			})

			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.header != "" {
				r.Header.Set(requestIDHeader, tc.header)
			}

			w := httptest.NewRecorder()
			RequestID()(next).ServeHTTP(w, r)

			require.True(t, found)
			assert.Equal(t, contextID, w.Header().Get(requestIDHeader))
			tc.check(t, contextID)
		})
	}
}

func TestLogger_RequestIDFromContext(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)

	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		logger.FromContext(r.Context()).Info("handled")
	})

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set(requestIDHeader, "from-header")
	r = r.WithContext(requestid.WithRequestID(r.Context(), "from-context"))

	Logger(&logger.Logger{Logger: zap.New(core)})(next).ServeHTTP(httptest.NewRecorder(), r)

	require.Equal(t, 1, logs.Len())
	assert.Equal(t, "from-context", logs.All()[0].ContextMap()[requestid.LogKey])
}
