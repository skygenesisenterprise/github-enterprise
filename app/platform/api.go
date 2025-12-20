package platform

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/skygenesisenterprise/github-enterprise/app/deployments"
	"github.com/skygenesisenterprise/github-enterprise/app/releases"
)

func (s *Server) validateRelease(c *gin.Context) {
	var req releases.ReleaseValidationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := releases.ReleaseValidationResponse{
		ReleaseID:         "mock-release-id",
		ValidationStatus:  releases.ValidationStatusApproved,
		ValidationMessage: "Release validated successfully",
	}

	c.JSON(http.StatusOK, response)
}

func (s *Server) authorizeDeployment(c *gin.Context) {
	var req deployments.DeploymentAuthorizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response := deployments.DeploymentAuthorizationResponse{
		DeploymentID:         "mock-deployment-id",
		AuthorizationStatus:  deployments.AuthorizationStatusApproved,
		AuthorizationMessage: "Deployment authorized successfully",
	}

	c.JSON(http.StatusOK, response)
}
