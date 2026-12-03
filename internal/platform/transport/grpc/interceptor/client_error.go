package interceptor

import (
	"context"
	"fmt"

	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func ClientError() grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		return fromGRPCError(invoker(ctx, method, req, reply, cc, opts...))
	}
}

func fromGRPCError(err error) error {
	if err == nil {
		return nil
	}

	st, ok := status.FromError(err)
	if !ok {
		return err
	}

	var sentinel error

	switch st.Code() {
	case codes.InvalidArgument:
		sentinel = apperrors.ErrInvalidArgument
	case codes.NotFound:
		sentinel = apperrors.ErrNotFound
	case codes.AlreadyExists:
		sentinel = apperrors.ErrConflict
	case codes.Unavailable:
		sentinel = apperrors.ErrUnavailable
	case codes.DeadlineExceeded:
		sentinel = apperrors.ErrDeadlineExceeded
	default:
		return err
	}

	return fmt.Errorf("%w: %w", sentinel, err)
}
