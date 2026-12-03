package interceptor

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"github.com/vladislav-koval/url-shortener/internal/platform/logger"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var appSentinels = []error{
	apperrors.ErrNotFound,
	apperrors.ErrInvalidArgument,
	apperrors.ErrConflict,
	apperrors.ErrAuthorization,
	apperrors.ErrUnauthenticated,
	apperrors.ErrUnavailable,
	apperrors.ErrDeadlineExceeded,
}

func TestFromGRPCError(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		assert.NoError(t, fromGRPCError(nil))
	})

	t.Run("non-status error passes through", func(t *testing.T) {
		err := errors.New("boom")
		assert.Same(t, err, fromGRPCError(err))
	})

	mapped := []struct {
		code codes.Code
		want error
	}{
		{codes.InvalidArgument, apperrors.ErrInvalidArgument},
		{codes.NotFound, apperrors.ErrNotFound},
		{codes.AlreadyExists, apperrors.ErrConflict},
		{codes.Unavailable, apperrors.ErrUnavailable},
		{codes.DeadlineExceeded, apperrors.ErrDeadlineExceeded},
	}

	for _, tc := range mapped {
		t.Run(tc.code.String(), func(t *testing.T) {
			err := fromGRPCError(status.Error(tc.code, "details"))

			assert.ErrorIs(t, err, tc.want)
			assert.Equal(t, tc.code, status.Code(err))
		})
	}

	notMapped := []codes.Code{
		codes.Internal,
		codes.Unknown,
		codes.Canceled,
		codes.Unauthenticated,
		codes.PermissionDenied,
	}

	for _, code := range notMapped {
		t.Run(code.String()+" not mapped", func(t *testing.T) {
			grpcErr := status.Error(code, "details")
			err := fromGRPCError(grpcErr)

			assert.Same(t, grpcErr, err)
			for _, sentinel := range appSentinels {
				assert.NotErrorIs(t, err, sentinel)
			}
		})
	}
}

func TestClientError(t *testing.T) {
	interceptor := ClientError()

	t.Run("maps invoker error", func(t *testing.T) {
		invoker := func(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error {
			return status.Error(codes.InvalidArgument, "invalid argument")
		}

		err := interceptor(context.Background(), "/svc/Method", nil, nil, nil, invoker)

		assert.ErrorIs(t, err, apperrors.ErrInvalidArgument)
	})

	t.Run("success passes through", func(t *testing.T) {
		invoker := func(context.Context, string, any, any, *grpc.ClientConn, ...grpc.CallOption) error {
			return nil
		}

		assert.NoError(t, interceptor(context.Background(), "/svc/Method", nil, nil, nil, invoker))
	})
}

func TestErrorMapping_RoundTrip(t *testing.T) {
	log := &logger.Logger{Logger: zap.NewNop()}

	roundTrip := func(err error) error {
		return fromGRPCError(handleError(log, "/svc/Method", err))
	}

	restored := []error{
		apperrors.ErrInvalidArgument,
		apperrors.ErrNotFound,
		apperrors.ErrConflict,
		apperrors.ErrUnavailable,
		apperrors.ErrDeadlineExceeded,
	}

	for _, sentinel := range restored {
		t.Run(sentinel.Error(), func(t *testing.T) {
			assert.ErrorIs(t, roundTrip(sentinel), sentinel)
		})
	}

	notRestored := []error{
		apperrors.ErrUnauthenticated,
		apperrors.ErrAuthorization,
		errors.New("unexpected"),
	}

	for _, err := range notRestored {
		t.Run(err.Error()+" not restored", func(t *testing.T) {
			got := roundTrip(err)

			for _, sentinel := range appSentinels {
				assert.NotErrorIs(t, got, sentinel)
			}
		})
	}
}
