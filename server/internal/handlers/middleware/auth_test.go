package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"task-tracker/pkg/utils"
)

var testJWTSecret = []byte("test-secret-32-bytes-minimum-!!!!")

func TestAuthMiddlewareRejectsRefreshToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.New()

	refreshToken, err := utils.GenerateRefresh(userID, 0, testJWTSecret)
	require.NoError(t, err)

	mf := NewMiddlewareFactory(nil, nil, testJWTSecret)

	router := gin.New()
	router.GET("/test", mf.authMiddleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  "access_token",
		Value: refreshToken,
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func TestAuthMiddlewareAcceptsAccessToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := uuid.New()

	accessToken, err := utils.GenerateAccess(userID, 0, testJWTSecret)
	require.NoError(t, err)

	mf := NewMiddlewareFactory(nil, nil, testJWTSecret)

	var actualUserID uuid.UUID

	router := gin.New()
	router.GET("/test", mf.authMiddleware(), func(c *gin.Context) {
		actualUserID = GetValidationContext(c).UserID
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.AddCookie(&http.Cookie{
		Name:  "access_token",
		Value: accessToken,
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, userID, actualUserID)
}

func TestAuthMiddlewareRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	mf := NewMiddlewareFactory(nil, nil, testJWTSecret)

	router := gin.New()
	router.GET("/test", mf.authMiddleware(), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusUnauthorized, recorder.Code)
}

func TestAuthMiddlewareRejectsInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mf := NewMiddlewareFactory(nil, nil, testJWTSecret)
	router := gin.New()
	router.GET("/test", mf.authMiddleware(), func(c *gin.Context) { c.Status(http.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: "garbage.token.value"})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAuthMiddlewareRejectsInvalidSignature(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userID := uuid.New()
	// Token signed with a different secret: signature validation must reject it.
	// Expiration is covered separately in pkg/utils JWT tests.
	token, err := utils.GenerateAccess(userID, 0, []byte("different-secret-32-bytes-min!!!!"))
	require.NoError(t, err)
	mf := NewMiddlewareFactory(nil, nil, testJWTSecret)
	router := gin.New()
	router.GET("/test", mf.authMiddleware(), func(c *gin.Context) { c.Status(http.StatusOK) })
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
