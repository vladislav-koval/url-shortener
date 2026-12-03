package grpcclient

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vladislav-koval/url-shortener/internal/platform/logger"
	"github.com/vladislav-koval/url-shortener/internal/platform/requestid"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func TestUnaryInterceptors_RequestIDKeptAcrossRetries(t *testing.T) {
	const failedAttempts = 2

	var attempts [][]string

	unavailableFirst := func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		attempts = append(attempts, metadata.ValueFromIncomingContext(ctx, "x-request-id"))

		if len(attempts) <= failedAttempts {
			return nil, status.Error(codes.Unavailable, "unavailable")
		}

		return handler(ctx, req)
	}

	lis := bufconn.Listen(1024 * 1024)

	srv := grpc.NewServer(grpc.UnaryInterceptor(unavailableFirst))
	healthpb.RegisterHealthServer(srv, health.NewServer())

	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(unaryInterceptors(Config{MaxRetries: 3, PerTimeout: time.Second})...),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	ctx := logger.WithLogger(context.Background(), &logger.Logger{Logger: zap.NewNop()})
	ctx = requestid.WithRequestID(ctx, "req-1")

	_, err = healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	require.NoError(t, err)

	require.Len(t, attempts, failedAttempts+1)
	for _, values := range attempts {
		assert.Equal(t, []string{"req-1"}, values)
	}
}
