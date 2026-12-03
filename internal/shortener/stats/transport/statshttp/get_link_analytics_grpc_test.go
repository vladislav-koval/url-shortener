package statshttp

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	analyticsv1 "github.com/vladislav-koval/url-shortener/api/gen/analytics/v1"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"github.com/vladislav-koval/url-shortener/internal/platform/logger"
	"github.com/vladislav-koval/url-shortener/internal/platform/requestid"
	"github.com/vladislav-koval/url-shortener/internal/platform/transport/grpc/interceptor"
	"github.com/vladislav-koval/url-shortener/internal/platform/transport/http/middleware"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/client"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/service"
	servicemocks "github.com/vladislav-koval/url-shortener/internal/shortener/stats/service/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

type fakeAnalyticsServer struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
	getLinkAnalytics func(ctx context.Context) error
}

func (s *fakeAnalyticsServer) GetLinkAnalytics(ctx context.Context, _ *analyticsv1.GetLinkAnalyticsRequest) (*analyticsv1.GetLinkAnalyticsResponse, error) {
	return nil, s.getLinkAnalytics(ctx)
}

func newGRPCTestHandler(t *testing.T, analyticsLog *logger.Logger, analytics *fakeAnalyticsServer) (*Handler, *grpc.Server, uuid.UUID) {
	t.Helper()

	lis := bufconn.Listen(1024 * 1024)

	srv := grpc.NewServer(grpc.ChainUnaryInterceptor(
		interceptor.RequestID(),
		interceptor.Logger(analyticsLog),
		interceptor.Error(),
		logging.UnaryServerInterceptor(interceptor.Logging()),
	))
	analyticsv1.RegisterAnalyticsServiceServer(srv, analytics)

	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			interceptor.ClientError(),
			interceptor.ClientRequestID(),
			logging.UnaryClientInterceptor(interceptor.Logging()),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	userID := uuid.New()

	repository := servicemocks.NewMockRepository(gomock.NewController(t))
	repository.EXPECT().
		GetLinkByShortCodeAndUserID(gomock.Any(), "abc1234", userID).
		Return(domain.Link{ShortCode: "abc1234"}, nil).
		Times(1)

	svc := service.NewService(repository, client.NewClient(conn))

	return NewHTTPHandler(svc), srv, userID
}

func TestGetLinkAnalytics_GRPCErrors(t *testing.T) {
	nopLog := &logger.Logger{Logger: zap.NewNop()}

	t.Run("invalid argument from analytics returns 400", func(t *testing.T) {
		handler, _, userID := newGRPCTestHandler(t, nopLog, &fakeAnalyticsServer{
			getLinkAnalytics: func(context.Context) error {
				return fmt.Errorf("granularity is too small for selected range: %w", apperrors.ErrInvalidArgument)
			},
		})

		w := httptest.NewRecorder()
		handler.GetLinkAnalytics(w, newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z"))

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("analytics unavailable returns 503", func(t *testing.T) {
		handler, srv, userID := newGRPCTestHandler(t, nopLog, &fakeAnalyticsServer{
			getLinkAnalytics: func(context.Context) error {
				t.Fatal("analytics must not be reached")
				return nil
			},
		})

		srv.Stop()

		w := httptest.NewRecorder()
		handler.GetLinkAnalytics(w, newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z"))

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	})

	t.Run("analytics deadline exceeded returns 504", func(t *testing.T) {
		handler, _, userID := newGRPCTestHandler(t, nopLog, &fakeAnalyticsServer{
			getLinkAnalytics: func(ctx context.Context) error {
				<-ctx.Done()
				return ctx.Err()
			},
		})

		r := newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z")
		ctx, cancel := context.WithTimeout(r.Context(), 100*time.Millisecond)
		defer cancel()

		w := httptest.NewRecorder()
		handler.GetLinkAnalytics(w, r.WithContext(ctx))

		assert.Equal(t, http.StatusGatewayTimeout, w.Code)
	})
}

func TestGetLinkAnalytics_RequestIDCorrelation(t *testing.T) {
	const requestID = "test-req-1"

	shortenerCore, shortenerLogs := observer.New(zapcore.DebugLevel)
	analyticsCore, analyticsLogs := observer.New(zapcore.DebugLevel)

	handler, _, userID := newGRPCTestHandler(t, &logger.Logger{Logger: zap.New(analyticsCore)}, &fakeAnalyticsServer{
		getLinkAnalytics: func(context.Context) error {
			return fmt.Errorf("granularity is too small for selected range: %w", apperrors.ErrInvalidArgument)
		},
	})

	h := middleware.ChainMiddlewares(
		http.HandlerFunc(handler.GetLinkAnalytics),
		middleware.RequestID(),
		middleware.Logger(&logger.Logger{Logger: zap.New(shortenerCore)}),
	)

	r := newAnalyticsTestRequest(userID, "abc1234", "from=2026-01-01T00:00:00Z")
	r.Header.Set("X-Request-ID", requestID)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, requestID, w.Header().Get("X-Request-ID"))

	for name, logs := range map[string]*observer.ObservedLogs{"shortener": shortenerLogs, "analytics": analyticsLogs} {
		t.Run(name, func(t *testing.T) {
			require.NotZero(t, logs.Len())
			for _, entry := range logs.All() {
				assert.Equal(t, requestID, entry.ContextMap()[requestid.LogKey], entry.Message)
			}

			assert.Equal(t, 1, logs.FilterLevelExact(zapcore.WarnLevel).Len())
		})
	}
}
