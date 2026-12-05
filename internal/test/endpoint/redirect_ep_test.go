package test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ntduc6403/bookmark-management/internal/api"
	redisPkg "github.com/ntduc6403/bookmark-management/pkg/redis"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
)

func TestRedirectEndPoint(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name           string
		setupMockRedis func(ctx context.Context, redisClient *redis.Client) *redis.Client

		setupTestHTTP    func(api api.Engine) *httptest.ResponseRecorder
		expectedStatus   int
		expectedResponse string
	}{
		{
			name: "success",
			setupMockRedis: func(ctx context.Context, redisClient *redis.Client) *redis.Client {
				redisClient.Set(ctx, "abcd1234", "http://example.com", 1000)
				return redisClient
			},
			setupTestHTTP: func(api api.Engine) *httptest.ResponseRecorder {

				req := httptest.NewRequest("GET", "/v1/links/redirect/abcd1234", nil)
				respRec := httptest.NewRecorder()
				api.ServeHTTP(respRec, req)
				return respRec
			},
			expectedStatus:   http.StatusFound,
			expectedResponse: "http://example.com",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := t.Context()

			redisClient := redisPkg.InitMockRedis(t)
			if tc.setupMockRedis != nil {
				redisClient = tc.setupMockRedis(ctx, redisClient)
			}
			testAPI := api.NewEngine(&api.Config{ServiceName: "bookmark", InstanceID: "123"}, redisClient)
			respRec := tc.setupTestHTTP(testAPI)
			assert.Equal(t, tc.expectedStatus, respRec.Code)
			if tc.expectedResponse != "" {
				assert.Equal(t, tc.expectedResponse, respRec.Header().Get("Location"))
			}
		})
	}
}
