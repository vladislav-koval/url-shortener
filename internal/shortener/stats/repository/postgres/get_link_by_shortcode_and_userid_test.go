package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vladislav-koval/url-shortener/internal/platform/apperrors"
	"github.com/vladislav-koval/url-shortener/internal/platform/repository/postgres/pool"
	"github.com/vladislav-koval/url-shortener/internal/shortener/stats/domain"
	"go.uber.org/mock/gomock"
)

func TestRepository_GetLinkByShortCodeAndUserID(t *testing.T) {
	userID := uuid.New()
	code := "abc1234"

	t.Run("success", func(t *testing.T) {
		repo, poolMock, rowMock, _ := initTest(t)

		createdAt := time.Date(2026, 8, 1, 12, 0, 0, 0, time.UTC)

		rowMock.EXPECT().
			Scan(gomock.Any(), gomock.Any(), gomock.Any()).
			DoAndReturn(func(dest ...any) error {
				*dest[0].(*string) = code
				*dest[1].(*string) = "https://example.com"
				*dest[2].(*time.Time) = createdAt
				return nil
			})

		poolMock.EXPECT().
			QueryRow(gomock.Any(), gomock.Any(), userID, code).
			Return(rowMock)

		link, err := repo.GetLinkByShortCodeAndUserID(context.Background(), code, userID)

		require.NoError(t, err)
		assert.Equal(t, domain.Link{
			ShortCode:   code,
			OriginalURL: "https://example.com",
			CreatedAt:   createdAt,
		}, link)
	})

	t.Run("no rows maps to not found", func(t *testing.T) {
		repo, poolMock, rowMock, _ := initTest(t)

		rowMock.EXPECT().
			Scan(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(pool.ErrNoRows)

		poolMock.EXPECT().
			QueryRow(gomock.Any(), gomock.Any(), userID, code).
			Return(rowMock)

		link, err := repo.GetLinkByShortCodeAndUserID(context.Background(), code, userID)

		assert.Equal(t, domain.Link{}, link)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("scan error", func(t *testing.T) {
		repo, poolMock, rowMock, _ := initTest(t)

		expectedErr := errors.New("connection refused")

		rowMock.EXPECT().
			Scan(gomock.Any(), gomock.Any(), gomock.Any()).
			Return(expectedErr)

		poolMock.EXPECT().
			QueryRow(gomock.Any(), gomock.Any(), userID, code).
			Return(rowMock)

		link, err := repo.GetLinkByShortCodeAndUserID(context.Background(), code, userID)

		assert.Equal(t, domain.Link{}, link)
		assert.ErrorIs(t, err, expectedErr)
		assert.NotErrorIs(t, err, apperrors.ErrNotFound)
	})
}
