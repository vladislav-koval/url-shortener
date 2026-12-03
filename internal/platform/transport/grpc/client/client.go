package grpcclient

import (
	"fmt"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/retry"
	"github.com/vladislav-koval/url-shortener/internal/platform/transport/grpc/interceptor"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
)

type GRPCClient struct {
	conn *grpc.ClientConn
}

func NewGRPCClient(cfg Config) (*GRPCClient, error) {
	conn, err := grpc.NewClient(
		cfg.Addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(unaryInterceptors(cfg)...),
		grpc.WithIdleTimeout(0),
		grpc.WithDisableServiceConfig(),
	)

	if err != nil {
		return nil, fmt.Errorf("could not create grpc client: %w", err)
	}

	conn.Connect()

	return &GRPCClient{
		conn: conn,
	}, nil
}

func unaryInterceptors(cfg Config) []grpc.UnaryClientInterceptor {
	retryOpts := []retry.CallOption{
		retry.WithCodes(codes.Unavailable, codes.DeadlineExceeded, codes.Aborted),
		retry.WithMax(cfg.MaxRetries),
		retry.WithPerRetryTimeout(cfg.PerTimeout),
	}

	logOpts := []logging.Option{
		logging.WithLogOnEvents(logging.PayloadReceived, logging.PayloadSent),
	}

	return []grpc.UnaryClientInterceptor{
		interceptor.ClientError(),
		interceptor.ClientRequestID(),
		logging.UnaryClientInterceptor(interceptor.Logging(), logOpts...),
		retry.UnaryClientInterceptor(retryOpts...),
	}
}

func (gc *GRPCClient) Conn() grpc.ClientConnInterface {
	return gc.conn
}

func (gc *GRPCClient) Close() error {
	return gc.conn.Close()
}
