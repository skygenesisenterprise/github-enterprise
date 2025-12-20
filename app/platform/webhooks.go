package platform

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/skygenesisenterprise/github-enterprise/app/github"
)

func (s *Server) handleGitHubWebhook(c *gin.Context) {
	signature := c.GetHeader("X-Hub-Signature-256")
	eventType := c.GetHeader("X-GitHub-Event")
	delivery := c.GetHeader("X-GitHub-Delivery")

	if signature == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing signature"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read body"})
		return
	}

	githubClient := github.NewClient(s.config.GitHub.AppID, nil, s.config.GitHub.BaseURL)
	if !githubClient.VerifyWebhookSignature(body, signature, s.config.GitHub.WebhookSecret) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	switch eventType {
	case "ping":
		s.handlePingEvent(c, delivery, body)
	case "installation":
		s.handleInstallationEvent(c, delivery, body)
	default:
		c.JSON(http.StatusOK, gin.H{"message": "Event received", "type": eventType})
	}
}

func (s *Server) handlePingEvent(c *gin.Context, delivery string, body []byte) {
	c.JSON(http.StatusOK, gin.H{
		"message":  "pong",
		"delivery": delivery,
	})
}

func (s *Server) handleInstallationEvent(c *gin.Context, delivery string, body []byte) {
	c.JSON(http.StatusOK, gin.H{
		"message":  "Installation event processed",
		"delivery": delivery,
	})
}
