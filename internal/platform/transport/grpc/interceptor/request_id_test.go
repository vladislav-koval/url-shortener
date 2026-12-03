package interceptor

import (
	"context"
	"net"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vladislav-koval/url-shortener/internal/platform/logger"
	"github.com/vladislav-koval/url-shortener/internal/platform/requestid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"
)

var testServerInfo = &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}

func TestRequestID(t *testing.T) {
	tests := []struct {
		name  string
		md    metadata.MD
		check func(t *testing.T, id string)
	}{
		{
			name: "valid id is kept",
			md:   metadata.Pairs(requestIDMetadataKey, "req-1"),
			check: func(t *testing.T, id string) {
				assert.Equal(t, "req-1", id)
			},
		},
		{
			name: "first of multiple values",
			md:   metadata.MD{requestIDMetadataKey: {"req-1", "req-2"}},
			check: func(t *testing.T, id string) {
				assert.Equal(t, "req-1", id)
			},
		},
		{
			name: "missing metadata is generated",
			check: func(t *testing.T, id string) {
				assert.True(t, requestid.IsValid(id))
			},
		},
		{
			name: "invalid id is replaced",
			md:   metadata.Pairs(requestIDMetadataKey, "req 1"),
			check: func(t *testing.T, id string) {
				assert.True(t, requestid.IsValid(id))
				assert.NotEqual(t, "req 1", id)
			},
		},
		{
			name: "too long id is replaced",
			md:   metadata.Pairs(requestIDMetadataKey, strings.Repeat("a", 129)),
			check: func(t *testing.T, id string) {
				assert.True(t, requestid.IsValid(id))
				assert.NotEqual(t, strings.Repeat("a", 129), id)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			if tc.md != nil {
				ctx = metadata.NewIncomingContext(ctx, tc.md)
			}

			var (
				id    string
				found bool
			)

			_, err := RequestID()(ctx, nil, testServerInfo, func(ctx context.Context, _ any) (any, error) {
				id, found = requestid.FromContext(ctx)
				return nil, nil
			})

			require.NoError(t, err)
			require.True(t, found)
			tc.check(t, id)
		})
	}
}

func TestClientRequestID(t *testing.T) {
	outgoingMetadata := func(t *testing.T, ctx context.Context) metadata.MD {
		t.Helper()

		var md metadata.MD

		invoker := func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
			md, _ = metadata.FromOutgoingContext(ctx)
			return nil
		}

		require.NoError(t, ClientRequestID()(ctx, "/svc/Method", nil, nil, nil, invoker))

		return md
	}

	t.Run("sets single value and keeps other metadata", func(t *testing.T) {
		ctx := metadata.AppendToOutgoingContext(context.Background(), "foo", "bar", requestIDMetadataKey, "stale")
		ctx = requestid.WithRequestID(ctx, "req-1")

		md := outgoingMetadata(t, ctx)

		assert.Equal(t, []string{"req-1"}, md.Get(requestIDMetadataKey))
		assert.Equal(t, []string{"bar"}, md.Get("foo"))
	})

	t.Run("without id in context metadata is unchanged", func(t *testing.T) {
		ctx := metadata.AppendToOutgoingContext(context.Background(), "foo", "bar")

		md := outgoingMetadata(t, ctx)

		assert.Empty(t, md.Get(requestIDMetadataKey))
		assert.Equal(t, []string{"bar"}, md.Get("foo"))
	})
}

func TestLogger_RequestIDField(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	ctx := requestid.WithRequestID(context.Background(), "req-1")

	_, err := Logger(&logger.Logger{Logger: zap.New(core)})(ctx, nil, testServerInfo, func(ctx context.Context, _ any) (any, error) {
		logger.FromContext(ctx).Info("handled")
		return nil, nil
	})

	require.NoError(t, err)
	require.Equal(t, 1, logs.Len())
	assert.Equal(t, "req-1", logs.All()[0].ContextMap()[requestid.LogKey])
}

type receivedCall struct {
	requestID string
	metadata  metadata.MD
}

// startHealthServer поднимает bufconn-сервер с RequestID → Logger; onCall вызывается
// внутри цепочки с серверным ctx, как это делал бы обработчик.
func startHealthServer(t *testing.T, log *logger.Logger, onCall func(ctx context.Context) error) *grpc.ClientConn {
	t.Helper()

	lis := bufconn.Listen(1024 * 1024)

	call := func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if err := onCall(ctx); err != nil {
			return nil, err
		}

		return handler(ctx, req)
	}

	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(RequestID(), Logger(log), call))
	healthpb.RegisterHealthServer(srv, health.NewServer())

	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(ClientRequestID()),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	return conn
}

func recordCall(got *receivedCall) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		got.requestID, _ = requestid.FromContext(ctx)
		got.metadata, _ = metadata.FromIncomingContext(ctx)

		logger.FromContext(ctx).Info("handled")

		return nil
	}
}

func check(ctx context.Context, conn *grpc.ClientConn) error {
	_, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	return err
}

func TestRequestID_GRPC(t *testing.T) {
	nopLog := &logger.Logger{Logger: zap.NewNop()}

	t.Run("propagated to server context, metadata and logs", func(t *testing.T) {
		core, logs := observer.New(zapcore.DebugLevel)

		var got receivedCall
		conn := startHealthServer(t, &logger.Logger{Logger: zap.New(core)}, recordCall(&got))

		ctx := metadata.AppendToOutgoingContext(context.Background(), "foo", "bar")
		ctx = requestid.WithRequestID(ctx, "req-1")

		require.NoError(t, check(ctx, conn))

		assert.Equal(t, "req-1", got.requestID)
		assert.Equal(t, []string{"req-1"}, got.metadata.Get(requestIDMetadataKey))
		assert.Equal(t, []string{"bar"}, got.metadata.Get("foo"))

		require.Equal(t, 1, logs.Len())
		assert.Equal(t, "req-1", logs.All()[0].ContextMap()[requestid.LogKey])
	})

	t.Run("direct call without metadata is generated", func(t *testing.T) {
		var got receivedCall
		conn := startHealthServer(t, nopLog, recordCall(&got))

		require.NoError(t, check(context.Background(), conn))

		assert.True(t, requestid.IsValid(got.requestID))
		assert.Empty(t, got.metadata.Get(requestIDMetadataKey))
	})

	t.Run("forwarded through second hop", func(t *testing.T) {
		var gotB receivedCall
		connB := startHealthServer(t, nopLog, recordCall(&gotB))

		connA := startHealthServer(t, nopLog, func(ctx context.Context) error {
			return check(ctx, connB)
		})

		require.NoError(t, check(requestid.WithRequestID(context.Background(), "req-1"), connA))

		assert.Equal(t, "req-1", gotB.requestID)
		assert.Equal(t, []string{"req-1"}, gotB.metadata.Get(requestIDMetadataKey))
	})
}
