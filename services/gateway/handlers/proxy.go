package handlers

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

type GatewayHandler struct {
	auctionServiceURL string
	bidServiceURL     string
	httpClient        *http.Client
}

func NewGatewayHandler(auctionServiceURL, bidServiceURL string) *GatewayHandler {
	return &GatewayHandler{
		auctionServiceURL: auctionServiceURL,
		bidServiceURL:     bidServiceURL,
		httpClient:        &http.Client{},
	}
}

func (h *GatewayHandler) ProxyToAuctionService(c *gin.Context) {
	h.proxyRequest(c, h.auctionServiceURL, "auction-service")
}

func (h *GatewayHandler) ProxyToBidService(c *gin.Context) {
	h.proxyRequest(c, h.bidServiceURL, "bid-service")
}

func (h *GatewayHandler) proxyRequest(c *gin.Context, targetURL, serviceName string) {
	// Build target URL
	path := c.Request.URL.Path
	// Remove /api/v1 prefix if present
	if strings.HasPrefix(path, "/api/v1") {
		path = strings.TrimPrefix(path, "/api/v1")
	}
	
	target, err := url.Parse(targetURL + path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to parse target URL",
		})
		return
	}

	// Copy query parameters
	target.RawQuery = c.Request.URL.RawQuery

	// Read request body
	var bodyBytes []byte
	if c.Request.Body != nil {
		bodyBytes, err = io.ReadAll(c.Request.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to read request body",
			})
			return
		}
	}

	// Create new request
	req, err := http.NewRequestWithContext(
		c.Request.Context(),
		c.Request.Method,
		target.String(),
		bytes.NewReader(bodyBytes),
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create proxy request",
		})
		return
	}

	// Copy headers (excluding hop-by-hop headers)
	for name, values := range c.Request.Header {
		// Skip hop-by-hop headers
		if isHopByHopHeader(name) {
			continue
		}
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}

	// Set content length if body exists
	if len(bodyBytes) > 0 {
		req.ContentLength = int64(len(bodyBytes))
	}

	// Make the request
	resp, err := h.httpClient.Do(req)
	if err != nil {
		fmt.Printf("Error proxying to %s: %v\n", serviceName, err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error": fmt.Sprintf("Service %s unavailable", serviceName),
		})
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for name, values := range resp.Header {
		if isHopByHopHeader(name) {
			continue
		}
		for _, value := range values {
			c.Header(name, value)
		}
	}

	// Copy status code
	c.Status(resp.StatusCode)

	// Copy response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to read response body",
		})
		return
	}

	c.Writer.Write(responseBody)
}

// isHopByHopHeader returns true if the header is a hop-by-hop header
func isHopByHopHeader(header string) bool {
	hopByHopHeaders := []string{
		"Connection",
		"Keep-Alive",
		"Proxy-Authenticate",
		"Proxy-Authorization",
		"Te",
		"Trailers",
		"Transfer-Encoding",
		"Upgrade",
	}

	headerLower := strings.ToLower(header)
	for _, hopHeader := range hopByHopHeaders {
		if strings.ToLower(hopHeader) == headerLower {
			return true
		}
	}
	return false
}