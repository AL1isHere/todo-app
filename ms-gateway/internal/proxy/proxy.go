package proxy

import (
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type ServiceProxy struct {
	authServiceURL string
	userServiceURL string
}

func NewServiceProxy(authServiceURL, userServiceURL string) *ServiceProxy {
	return &ServiceProxy{
		authServiceURL: authServiceURL,
		userServiceURL: userServiceURL,
	}
}

func (p *ServiceProxy) ProxyRequest(c *gin.Context, targetURL string) {
	// Build target URL
	targetPath := c.Request.URL.Path
	targetQuery := c.Request.URL.RawQuery
	fullURL := targetURL + targetPath
	if targetQuery != "" {
		fullURL += "?" + targetQuery
	}

	// Create new request
	req, err := http.NewRequest(c.Request.Method, fullURL, c.Request.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create request"})
		return
	}

	// Copy headers
	for key, values := range c.Request.Header {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}

	// Forward request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "service unavailable"})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			c.Header(key, value)
		}
	}

	// Copy response body
	c.Status(resp.StatusCode)
	io.Copy(c.Writer, resp.Body)
}

func (p *ServiceProxy) HandleAuth(c *gin.Context) {
	p.ProxyRequest(c, p.authServiceURL)
}

func (p *ServiceProxy) HandleUser(c *gin.Context) {
	// Remove /users prefix and forward to user service
	originalPath := c.Request.URL.Path
	c.Request.URL.Path = strings.TrimPrefix(originalPath, "")
	p.ProxyRequest(c, p.userServiceURL)
}
