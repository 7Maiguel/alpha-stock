package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCORSMiddleware(t *testing.T) {
	// Setup a router with the middleware
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORSMiddleware())
	r.GET("/test-cors", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Perform a request
	req, _ := http.NewRequest("GET", "/test-cors", nil)
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	// Assertions
	assert.Equal(t, "*", resp.Header().Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", resp.Header().Get("Access-Control-Allow-Credentials"))
	assert.Contains(t, resp.Header().Get("Access-Control-Allow-Headers"), "Content-Type")
	assert.Contains(t, resp.Header().Get("Access-Control-Allow-Methods"), "GET")
}

func TestSetupRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := SetupRouter()
	assert.NotNil(t, r)
}
