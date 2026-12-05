package repository

import (
	"context"
	"testing"

	redisPkg "github.com/ntduc6403/bookmark-management/pkg/redis"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestURLStorage_StoreURL(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		setupMock   func() *redis.Client
		expectedErr error
		verifyFunc  func(ctx context.Context, c *redis.Client)
	}{
		{
			name: "normal case",
			setupMock: func() *redis.Client {

				mock := redisPkg.InitMockRedis(t)
				return mock
			},

			expectedErr: nil,
			verifyFunc: func(ctx context.Context, c *redis.Client) {

				url, err := c.Get(ctx, "1234567").Result()
				assert.Nil(t, err)
				assert.Equal(t, url, "https://example.com")
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			redisMock := tc.setupMock()
			testRepo := NewURLStorage(redisMock)

			err := testRepo.StoreURL(ctx, "1234567", "https://example.com", 12312)
			assert.Equal(t, tc.expectedErr, err)
			if err == nil {
				tc.verifyFunc(ctx, redisMock)
			}
		})

	}
}
func TestGetURL(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		code        string
		setupMock   func(ctx context.Context) *redis.Client
		expectedErr error
		expectedURL string
	}{
		{
			name: "normal case",
			code: "1234567",
			setupMock: func(ctx context.Context) *redis.Client {
				mock := redisPkg.InitMockRedis(t)
				err := mock.Set(ctx, "1234567", "https://example.com", 0).Err()
				require.NoError(t, err)

				return mock
			},
			expectedURL: "https://example.com",
			expectedErr: nil,
		},
		{
			name: "not found",
			code: "not-exists",
			setupMock: func(ctx context.Context) *redis.Client {
				return redisPkg.InitMockRedis(t)
			},
			expectedURL: "",
			expectedErr: redis.Nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()
			redisMock := tc.setupMock(ctx)
			testRepo := NewURLStorage(redisMock)

			url, err := testRepo.GetURL(ctx, tc.code)
			assert.Equal(t, tc.expectedErr, err)
			assert.Equal(t, tc.expectedURL, url)

		})

	}

}
