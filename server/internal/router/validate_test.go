package router

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestValidatePoliciesSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.GET("/health", func(c *gin.Context) {})
	engine.POST("/api/login", func(c *gin.Context) {})

	policies := map[RouteKey]Policy{
		{Method: "GET", Path: "/health"}: {
			Access: AccessPublic,
		},
		{Method: "POST", Path: "/api/login"}: {
			Access: AccessPublic,
		},
	}

	err := ValidatePolicies(engine.Routes(), policies)

	require.NoError(t, err)
}

func TestValidatePoliciesDetectsMissingPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.GET("/health", func(c *gin.Context) {})
	engine.POST("/api/login", func(c *gin.Context) {})

	policies := map[RouteKey]Policy{
		{Method: "GET", Path: "/health"}: {
			Access: AccessPublic,
		},
	}

	err := ValidatePolicies(engine.Routes(), policies)

	require.Error(t, err)
	require.ErrorContains(t, err, "POST /api/login")
}

func TestValidatePoliciesDetectsUnusedPolicy(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.GET("/health", func(c *gin.Context) {})

	policies := map[RouteKey]Policy{
		{Method: "GET", Path: "/health"}: {
			Access: AccessPublic,
		},
		{Method: "POST", Path: "/api/deleted-route"}: {
			Access: AccessAuthenticated,
		},
	}

	err := ValidatePolicies(engine.Routes(), policies)

	require.Error(t, err)
	require.ErrorContains(t, err, "POST /api/deleted-route")
}
