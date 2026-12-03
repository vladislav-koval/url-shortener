package interceptor

import (
	"context"

	"github.com/vladislav-koval/url-shortener/internal/platform/requestid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const requestIDMetadataKey = "x-request-id"

func RequestID() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		var id string
		if values := metadata.ValueFromIncomingContext(ctx, requestIDMetadataKey); len(values) > 0 {
			id = values[0]
		}

		if !requestid.IsValid(id) {
			id = requestid.New()
		}

		return handler(requestid.WithRequestID(ctx, id), req)
	}
}

// ClientRequestID ставит ровно одно значение x-request-id из ctx, не трогая остальные
// outgoing metadata. Должен стоять до retry: каждая попытка копирует outgoing metadata
// родительского ctx, поэтому идентификатор одинаков во всех попытках.
func ClientRequestID() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		id, ok := requestid.FromContext(ctx)
		if !ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}

		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			md = metadata.MD{}
		}

		md.Set(requestIDMetadataKey, id)

		return invoker(metadata.NewOutgoingContext(ctx, md), method, req, reply, cc, opts...)
	}
}
